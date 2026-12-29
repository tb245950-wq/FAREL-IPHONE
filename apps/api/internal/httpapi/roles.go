package httpapi

import (
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
)

func roleAudit(tx *sql.Tx, org, actor, action, object string, details any) error {
	body, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO audit_logs(id,organization_id,actor_id,action,object_type,object_id,outcome,details) VALUES(gen_random_uuid(),$1,$2,$3,'role',$4,'success',$5)", org, actor, action, object, body)
	return err
}

func (a *AuthAPI) roles(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,name,description,system_defined,status FROM roles WHERE system_defined OR organization_id=$1 ORDER BY system_defined DESC,name", orgID(c))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var id, name, description, status string
		var system bool
		if rows.Scan(&id, &name, &description, &system, &status) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		result = append(result, gin.H{"id": id, "name": name, "description": description, "system_defined": system, "status": status})
	}
	c.JSON(200, gin.H{"status": "ok", "data": result})
}

func (a *AuthAPI) role(c *gin.Context) {
	id := c.Param("roleID")
	if !uuidPattern.MatchString(id) {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var name, description, status string
	var system bool
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT name,description,system_defined,status FROM roles WHERE id=$1 AND (system_defined OR organization_id=$2)", id, orgID(c)).Scan(&name, &description, &system, &status)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT p.name FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE rp.role_id=$1 ORDER BY p.name", id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	perms := make([]string, 0)
	for rows.Next() {
		var key string
		if rows.Scan(&key) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		perms = append(perms, key)
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": id, "name": name, "description": description, "system_defined": system, "status": status, "permissions": perms}})
}

func (a *AuthAPI) createRole(c *gin.Context) {
	var input struct{ Name, Description string }
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "INVALID_INPUT", "Invalid role")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if len(input.Name) < 2 || len(input.Name) > 80 || len(input.Description) > 500 {
		fail(c, 400, "INVALID_INPUT", "Invalid role")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO roles(id,name,description,organization_id,system_defined) VALUES(gen_random_uuid(),$1,$2,$3,false) RETURNING id", input.Name, input.Description, orgID(c)).Scan(&id)
	if err != nil {
		fail(c, 409, "ROLE_CONFLICT", "Role cannot be created")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "role.create", id, gin.H{"name": input.Name}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}

func (a *AuthAPI) updateRole(c *gin.Context) {
	id := c.Param("roleID")
	if !uuidPattern.MatchString(id) {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var input struct{ Name, Description string }
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "INVALID_INPUT", "Invalid role")
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if len(input.Name) < 2 || len(input.Name) > 80 || len(input.Description) > 500 {
		fail(c, 400, "INVALID_INPUT", "Invalid role")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE roles SET name=$1,description=$2 WHERE id=$3 AND organization_id=$4 AND NOT system_defined AND status='ACTIVE'", input.Name, input.Description, id, orgID(c))
	if err != nil {
		fail(c, 409, "ROLE_CONFLICT", "Role cannot be updated")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "role.update", id, gin.H{"name": input.Name}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) updateRolePermissions(c *gin.Context) {
	id := c.Param("roleID")
	if !uuidPattern.MatchString(id) {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var input struct{ Permissions []string }
	if c.ShouldBindJSON(&input) != nil || len(input.Permissions) > 32 {
		fail(c, 400, "INVALID_INPUT", "Invalid grants")
		return
	}
	allowed := map[string]bool{}
	for _, p := range input.Permissions {
		if !delegableRead[p] || allowed[p] {
			fail(c, 403, "NON_DELEGABLE", "Permission cannot be delegated")
			return
		}
		allowed[p] = true
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var active bool
	err = tx.QueryRowContext(c.Request.Context(), "SELECT status='ACTIVE' FROM roles WHERE id=$1 AND organization_id=$2 AND NOT system_defined FOR UPDATE", id, orgID(c)).Scan(&active)
	if err != nil || !active {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var assignedToSelf bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM member_roles WHERE organization_id=$1 AND user_id=$2 AND role_id=$3)", orgID(c), userID(c), id).Scan(&assignedToSelf) != nil || assignedToSelf {
		fail(c, 403, "SELF_CHANGE_DENIED", "Cannot change own effective permissions")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "DELETE FROM role_permissions WHERE role_id=$1", id); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	for p := range allowed {
		result, insertErr := tx.ExecContext(c.Request.Context(), "INSERT INTO role_permissions(role_id,permission_id) SELECT $1,id FROM permissions WHERE name=$2 AND delegable", id, p)
		if insertErr != nil {
			fail(c, 403, "NON_DELEGABLE", "Permission cannot be delegated")
			return
		}
		n, _ := result.RowsAffected()
		if n != 1 {
			fail(c, 403, "NON_DELEGABLE", "Permission cannot be delegated")
			return
		}
	}
	if roleAudit(tx, orgID(c), userID(c), "role.grants.update", id, gin.H{"permissions": input.Permissions}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

var delegableRead = map[string]bool{
	"dashboard.read": true, "target.read": true, "finding.read": true, "finding.history.read": true,
	"prediction.read": true, "remediation.read": true, "reassessment.read": true,
}

func (a *AuthAPI) archiveRole(c *gin.Context) {
	id := c.Param("roleID")
	if !uuidPattern.MatchString(id) {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))", orgID(c)); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	var active bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT status='ACTIVE' FROM roles WHERE id=$1 AND organization_id=$2 AND NOT system_defined FOR UPDATE", id, orgID(c)).Scan(&active) != nil || !active {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var count int
	if tx.QueryRowContext(c.Request.Context(), "SELECT count(*) FROM member_roles WHERE organization_id=$1 AND role_id=$2", orgID(c), id).Scan(&count) != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if count > 0 {
		fail(c, 409, "ROLE_ASSIGNED", "Revoke assignments first")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE roles SET status='ARCHIVED' WHERE id=$1", id); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "role.archive", id, gin.H{}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) assignments(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT mr.user_id,mr.role_id FROM member_roles mr WHERE mr.organization_id=$1 ORDER BY mr.user_id,mr.role_id", orgID(c))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var user, role string
		if rows.Scan(&user, &role) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		result = append(result, gin.H{"user_id": user, "role_id": role})
	}
	c.JSON(200, gin.H{"status": "ok", "data": result})
}

func (a *AuthAPI) assignRole(c *gin.Context) {
	var input struct{ UserID, RoleID string }
	if c.ShouldBindJSON(&input) != nil || !uuidPattern.MatchString(input.UserID) || !uuidPattern.MatchString(input.RoleID) {
		fail(c, 400, "INVALID_INPUT", "Invalid assignment")
		return
	}
	if input.UserID == userID(c) {
		fail(c, 403, "SELF_CHANGE_DENIED", "Cannot change own role")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))", orgID(c)); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	var active bool
	err = tx.QueryRowContext(c.Request.Context(), "SELECT active FROM organization_members WHERE organization_id=$1 AND user_id=$2", orgID(c), input.UserID).Scan(&active)
	if err != nil || !active {
		fail(c, 404, "NOT_FOUND", "Member not found")
		return
	}
	err = tx.QueryRowContext(c.Request.Context(), "SELECT status='ACTIVE' FROM roles WHERE id=$1 AND (system_defined OR organization_id=$2)", input.RoleID, orgID(c)).Scan(&active)
	if err != nil || !active {
		fail(c, 404, "NOT_FOUND", "Role not found")
		return
	}
	var conflicting bool
	if err = tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM roles requested JOIN member_roles mr ON mr.organization_id=$2 AND mr.user_id=$3 JOIN roles existing_role ON existing_role.id=mr.role_id WHERE requested.id=$1 AND requested.system_defined AND existing_role.system_defined AND existing_role.id<>requested.id)", input.RoleID, orgID(c), input.UserID).Scan(&conflicting); err != nil || conflicting {
		fail(c, 409, "ROLE_CONFLICT", "Replace the existing system role first")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", orgID(c), input.UserID, input.RoleID); err != nil {
		fail(c, 403, "FORBIDDEN", "Assignment denied")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "role.assignment.create", input.RoleID, gin.H{"user_id": input.UserID}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) revokeRole(c *gin.Context) {
	target, role := c.Param("userID"), c.Param("roleID")
	if !uuidPattern.MatchString(target) || !uuidPattern.MatchString(role) {
		fail(c, 404, "NOT_FOUND", "Assignment not found")
		return
	}
	if target == userID(c) {
		fail(c, 403, "SELF_CHANGE_DENIED", "Cannot change own role")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))", orgID(c)); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	var isAdmin bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM roles WHERE id=$1 AND system_defined AND name='Administrator')", role).Scan(&isAdmin) != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if isAdmin {
		var count int
		err = tx.QueryRowContext(c.Request.Context(), "SELECT count(DISTINCT m.user_id) FROM organization_members m JOIN users u ON u.id=m.user_id AND u.active JOIN member_roles mr ON mr.organization_id=m.organization_id AND mr.user_id=m.user_id JOIN roles r ON r.id=mr.role_id WHERE m.organization_id=$1 AND m.active AND r.system_defined AND r.name='Administrator'", orgID(c)).Scan(&count)
		if err != nil || count <= 1 {
			fail(c, 409, "LAST_ADMIN", "Last Administrator is protected")
			return
		}
	}
	result, err := tx.ExecContext(c.Request.Context(), "DELETE FROM member_roles WHERE organization_id=$1 AND user_id=$2 AND role_id=$3", orgID(c), target, role)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Assignment not found")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "role.assignment.revoke", role, gin.H{"user_id": target}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) roleHistory(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT action,object_id,details,occurred_at FROM audit_logs WHERE organization_id=$1 AND object_type='role' ORDER BY occurred_at DESC LIMIT 100", orgID(c))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var action, id string
		var details []byte
		var at any
		if rows.Scan(&action, &id, &details, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		result = append(result, gin.H{"action": action, "object_id": id, "details": json.RawMessage(details), "occurred_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": result})
}

func (a *AuthAPI) members(c *gin.Context) {
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT u.id,u.email,m.active FROM organization_members m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 ORDER BY u.email", orgID(c))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	result := make([]gin.H, 0)
	for rows.Next() {
		var id, email string
		var active bool
		if rows.Scan(&id, &email, &active) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		result = append(result, gin.H{"id": id, "email": email, "active": active})
	}
	c.JSON(200, gin.H{"status": "ok", "data": result})
}

func (a *AuthAPI) memberStatus(c *gin.Context) {
	target := c.Param("userID")
	var input struct{ Active *bool }
	if !uuidPattern.MatchString(target) || c.ShouldBindJSON(&input) != nil || input.Active == nil {
		fail(c, 400, "INVALID_INPUT", "Invalid member status")
		return
	}
	if target == userID(c) && !*input.Active {
		fail(c, 403, "SELF_CHANGE_DENIED", "Cannot suspend yourself")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "SELECT pg_advisory_xact_lock(hashtextextended($1::text,0))", orgID(c)); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if !*input.Active {
		var isAdmin bool
		if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM member_roles mr JOIN roles r ON r.id=mr.role_id WHERE mr.organization_id=$1 AND mr.user_id=$2 AND r.system_defined AND r.name='Administrator')", orgID(c), target).Scan(&isAdmin) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		if isAdmin {
			var count int
			if tx.QueryRowContext(c.Request.Context(), "SELECT count(DISTINCT m.user_id) FROM organization_members m JOIN users u ON u.id=m.user_id AND u.active JOIN member_roles mr ON mr.organization_id=m.organization_id AND mr.user_id=m.user_id JOIN roles r ON r.id=mr.role_id WHERE m.organization_id=$1 AND m.active AND r.system_defined AND r.name='Administrator'", orgID(c)).Scan(&count) != nil || count <= 1 {
				fail(c, 409, "LAST_ADMIN", "Last Administrator is protected")
				return
			}
		}
	}
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE organization_members SET active=$1 WHERE organization_id=$2 AND user_id=$3", *input.Active, orgID(c), target)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Member not found")
		return
	}
	if roleAudit(tx, orgID(c), userID(c), "member.status", target, gin.H{"active": *input.Active}) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
