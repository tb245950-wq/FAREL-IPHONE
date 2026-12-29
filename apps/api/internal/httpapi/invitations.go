package httpapi

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"
	"vulnsight/api/internal/auth"
)

func (a *AuthAPI) invite(c *gin.Context) {
	var input struct{ Email, RoleID string }
	if c.ShouldBindJSON(&input) != nil || !uuidPattern.MatchString(input.RoleID) || a.mailDir == "" {
		fail(c, 400, "INVALID_INPUT", "Invalid invitation")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 254 || !strings.Contains(email, "@") {
		fail(c, 400, "INVALID_INPUT", "Invalid invitation")
		return
	}
	var active bool
	if a.db.QueryRowContext(c.Request.Context(), "SELECT status='ACTIVE' FROM roles WHERE id=$1 AND (system_defined OR organization_id=$2)", input.RoleID, orgID(c)).Scan(&active) != nil || !active {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	token, err := randomToken()
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO invitations(organization_id,email,role_id,inviter_id,token_hash,expires_at) VALUES($1,$2,$3,$4,$5,now()+interval '24 hours')", orgID(c), email, input.RoleID, userID(c), digest(token)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	if err = sendLocalMail(a.mailDir, email, "VulnSight invitation", a.origin+"/invite?token="+token); err != nil {
		fail(c, 503, "MAIL_UNAVAILABLE", "Invitation unavailable")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "member.invite", input.RoleID, gin.H{"email_digest": digest(email)}) != nil || tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok"})
}

func (a *AuthAPI) acceptInvitation(c *gin.Context) {
	var input struct{ Token, Password string }
	if c.ShouldBindJSON(&input) != nil || len(input.Token) != 43 {
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired invitation")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var org, email, role, inviter string
	err = tx.QueryRowContext(c.Request.Context(), "SELECT organization_id,email,role_id,inviter_id FROM invitations WHERE token_hash=$1 AND accepted_at IS NULL AND expires_at>now() FOR UPDATE", digest(input.Token)).Scan(&org, &email, &role, &inviter)
	if err != nil {
		if err == sql.ErrNoRows && tx.QueryRowContext(c.Request.Context(), "SELECT organization_id,inviter_id FROM invitations WHERE token_hash=$1 AND accepted_at IS NULL AND expires_at<=now()", digest(input.Token)).Scan(&org, &inviter) == nil {
			_ = a.auditAuth(c.Request.Context(), org, inviter, "invitation_expired", "denied", "", sourceDigest(c))
		}
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired invitation")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))", org); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	var roleActive bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT status='ACTIVE' FROM roles WHERE id=$1 AND (system_defined OR organization_id=$2)", role, org).Scan(&roleActive) != nil || !roleActive {
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired invitation")
		return
	}
	var inviterActive bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM organization_members m JOIN users u ON u.id=m.user_id AND u.active JOIN member_roles mr ON mr.organization_id=m.organization_id AND mr.user_id=m.user_id JOIN roles r ON r.id=mr.role_id AND r.status='ACTIVE' JOIN role_permissions rp ON rp.role_id=r.id JOIN permissions p ON p.id=rp.permission_id WHERE m.organization_id=$1 AND m.user_id=$2 AND m.active AND p.name='member.invite' AND (r.system_defined OR r.organization_id=m.organization_id))", org, inviter).Scan(&inviterActive) != nil || !inviterActive {
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired invitation")
		return
	}
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "SELECT id FROM users WHERE email=$1", email).Scan(&id)
	if err == sql.ErrNoRows {
		if !auth.ValidPassword(input.Password) {
			fail(c, 400, "INVALID_INPUT", "Password does not meet policy")
			return
		}
		hash, hashErr := auth.HashPassword(input.Password)
		if hashErr != nil {
			fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
			return
		}
		if tx.QueryRowContext(c.Request.Context(), "INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", email, hash).Scan(&id) != nil {
			fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
			return
		}
	} else if err == nil {
		// Existing users must authenticate; an invitation alone cannot reset their global password.
		token, cookieErr := c.Cookie(sessionCookie)
		var sessionUser string
		if cookieErr != nil || tx.QueryRowContext(c.Request.Context(), "SELECT s.user_id FROM sessions s JOIN users u ON u.id=s.user_id AND u.active WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>now() AND s.last_seen_at>now()-interval '30 minutes'", digest(token)).Scan(&sessionUser) != nil || sessionUser != id {
			fail(c, 401, "UNAUTHORIZED", "Sign in as the invited user")
			return
		}
	} else {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO organization_members(organization_id,user_id) VALUES($1,$2) ON CONFLICT (organization_id,user_id) DO UPDATE SET active=true", org, id); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	var conflicting bool
	if err = tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM roles requested JOIN member_roles mr ON mr.organization_id=$2 AND mr.user_id=$3 JOIN roles existing_role ON existing_role.id=mr.role_id WHERE requested.id=$1 AND requested.system_defined AND existing_role.system_defined AND existing_role.id<>requested.id)", role, org, id).Scan(&conflicting); err != nil || conflicting {
		fail(c, 403, "FORBIDDEN", "Invitation role conflicts with membership")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", org, id, role); err != nil {
		fail(c, 403, "FORBIDDEN", "Invitation role unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE invitations SET accepted_at=now() WHERE token_hash=$1", digest(input.Token)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	if roleAudit(tx, org, inviter, "invitation.accept", role, gin.H{"user_id": id}) != nil || tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
