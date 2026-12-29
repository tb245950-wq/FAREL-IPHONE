package httpapi

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"vulnsight/api/internal/auth"
)

func (a *AuthAPI) changePassword(c *gin.Context) {
	var input struct{ CurrentPassword, NewPassword string }
	if c.ShouldBindJSON(&input) != nil || !auth.ValidPassword(input.NewPassword) {
		fail(c, 400, "INVALID_INPUT", "Invalid password request")
		return
	}
	var encoded string
	if a.db.QueryRowContext(c.Request.Context(), "SELECT password_hash FROM users WHERE id=$1", userID(c)).Scan(&encoded) != nil ||
		!auth.VerifyPassword(encoded, input.CurrentPassword) {
		fail(c, 401, "INVALID_CREDENTIALS", "Invalid credentials")
		return
	}
	hash, err := auth.HashPassword(input.NewPassword)
	if err != nil {
		fail(c, 400, "INVALID_INPUT", "Invalid password request")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2", hash, userID(c)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", userID(c)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO auth_audit_events(user_id,action,outcome,source_digest) VALUES($1,'password_change','success',$2)", userID(c), sourceDigest(c)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	a.cookie(c, "", -1)
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) recovery(c *gin.Context) {
	var input struct{ Email string }
	if c.ShouldBindJSON(&input) != nil || a.mailDir == "" {
		fail(c, 400, "INVALID_INPUT", "Invalid recovery request")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 254 || !strings.Contains(email, "@") {
		fail(c, 400, "INVALID_INPUT", "Invalid recovery request")
		return
	}
	var id string
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT id FROM users WHERE email=$1 AND active", email).Scan(&id)
	if err == sql.ErrNoRows {
		c.JSON(200, gin.H{"status": "ok"})
		return
	}
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	token, err := randomToken()
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO password_resets(user_id,token_hash,expires_at) VALUES($1,$2,now()+interval '15 minutes')", id, digest(token)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if err = sendLocalMail(a.mailDir, email, "VulnSight password reset", a.origin+"/reset?token="+token); err != nil {
		fail(c, 503, "MAIL_UNAVAILABLE", "Recovery unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO auth_audit_events(user_id,action,outcome,email_digest,source_digest) VALUES($1,'recovery_request','success',$2,$3)", id, digest(email), sourceDigest(c)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) reset(c *gin.Context) {
	var input struct{ Token, Password string }
	if c.ShouldBindJSON(&input) != nil || len(input.Token) != 43 || !auth.ValidPassword(input.Password) {
		fail(c, 400, "INVALID_INPUT", "Invalid reset request")
		return
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		fail(c, 400, "INVALID_INPUT", "Invalid reset request")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "UPDATE password_resets SET consumed_at=now() WHERE token_hash=$1 AND consumed_at IS NULL AND expires_at>now() RETURNING user_id", digest(input.Token)).Scan(&id)
	if err == sql.ErrNoRows {
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired token")
		return
	}
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2 AND active", hash, id)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	changed, _ := result.RowsAffected()
	if changed != 1 {
		fail(c, 400, "INVALID_TOKEN", "Invalid or expired token")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE sessions SET revoked_at=now() WHERE user_id=$1 AND revoked_at IS NULL", id); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO auth_audit_events(user_id,action,outcome,source_digest) VALUES($1,'password_reset','success',$2)", id, sourceDigest(c)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	a.cookie(c, "", -1)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
