package httpapi

import "github.com/gin-gonic/gin"

func (a *AuthAPI) myPermissions(c *gin.Context) {
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT DISTINCT p.name FROM member_roles mr JOIN roles r ON r.id=mr.role_id AND r.status='ACTIVE' JOIN role_permissions rp ON rp.role_id=r.id JOIN permissions p ON p.id=rp.permission_id WHERE mr.organization_id=$1 AND mr.user_id=$2 AND (r.system_defined OR r.organization_id=mr.organization_id) ORDER BY p.name", orgID(c), userID(c))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var name string
		if rows.Scan(&name) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, name)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
