package httpapi

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

const maxEvidenceSize = 10 << 20

var evidenceTypes = map[string]string{".pdf": "application/pdf", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".txt": "text/plain", ".log": "text/plain", ".json": "application/json"}

func evidenceUUID() (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
}
func validEvidence(name, declared string, raw []byte) (string, bool) {
	kind := evidenceTypes[strings.ToLower(filepath.Ext(name))]
	if kind == "" || declared != kind || len(raw) == 0 || len(raw) > maxEvidenceSize {
		return "", false
	}
	switch kind {
	case "application/pdf":
		return kind, bytes.HasPrefix(raw, []byte("%PDF-")) && bytes.Contains(raw, []byte("%%EOF"))
	case "image/png", "image/jpeg":
		cfg, format, e := image.DecodeConfig(bytes.NewReader(raw))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 10000 || cfg.Height > 10000 || int64(cfg.Width)*int64(cfg.Height) > 20000000 || !((kind == "image/png" && format == "png") || (kind == "image/jpeg" && format == "jpeg")) {
			return kind, false
		}
		_, _, e = image.Decode(bytes.NewReader(raw))
		return kind, e == nil
	case "application/json":
		var x any
		d := json.NewDecoder(bytes.NewReader(raw))
		return kind, d.Decode(&x) == nil && d.Decode(new(any)) == io.EOF
	default:
		return kind, utf8.Valid(raw) && !bytes.ContainsRune(raw, 0) && !bytes.HasPrefix(bytes.ToLower(bytes.TrimSpace(raw)), []byte("<html")) && http.DetectContentType(raw) != "text/html; charset=utf-8"
	}
}
func cleanFilename(raw string) string {
	name := filepath.Base(strings.ReplaceAll(raw, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name)
	if name == "." || name == "" || len(name) > 200 {
		return ""
	}
	return name
}
func (a *AuthAPI) evidenceRoot() (*os.Root, error) {
	if !filepath.IsAbs(a.evidenceDir) {
		return nil, os.ErrInvalid
	}
	return os.OpenRoot(a.evidenceDir)
}

func (a *AuthAPI) uploadEvidence(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	if a.evidenceDir == "" {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxEvidenceSize+(1<<20))
	reader, e := c.Request.MultipartReader()
	if e != nil {
		fail(c, 400, "INVALID_EVIDENCE", "Multipart file required")
		return
	}
	part, e := reader.NextPart()
	if e != nil || part.FormName() != "file" {
		fail(c, 400, "INVALID_EVIDENCE", "One file required")
		return
	}
	name := cleanFilename(part.FileName())
	if name == "" {
		fail(c, 400, "INVALID_EVIDENCE", "Invalid filename")
		return
	}
	declared := part.Header.Get("Content-Type")
	raw, e := io.ReadAll(io.LimitReader(part, maxEvidenceSize+1))
	if e != nil || len(raw) > maxEvidenceSize {
		fail(c, 413, "EVIDENCE_TOO_LARGE", "Evidence exceeds 10 MiB")
		return
	}
	if extra, err := reader.NextPart(); err != io.EOF || extra != nil {
		fail(c, 400, "INVALID_EVIDENCE", "One file required")
		return
	}
	kind, ok := validEvidence(name, declared, raw)
	if !ok {
		fail(c, 400, "INVALID_EVIDENCE", "Unsupported or invalid file")
		return
	}
	root, e := a.evidenceRoot()
	if e != nil {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	defer root.Close()
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var assigned bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM remediation_tasks WHERE organization_id=$1 AND id=$2 AND assignee_id=$3 AND status IN ('open','in_progress','reopened','submitted','under_verification'))", orgID(c), c.Param("taskID"), userID(c)).Scan(&assigned) != nil || !assigned {
		fail(c, 404, "NOT_FOUND", "Assigned task not found")
		return
	}
	storage, e := evidenceUUID()
	if e != nil {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	f, e := root.OpenFile(storage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	if _, e = f.Write(raw); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		root.Remove(storage)
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	// shortcut: a crash after file sync and before SQL commit can leave an orphan UUID file; reconcile only against immutable metadata before cleanup.
	committed := false
	defer func() {
		if !committed {
			root.Remove(storage)
		}
	}()
	sum := sha256.Sum256(raw)
	digest := hex.EncodeToString(sum[:])
	var updateID, id string
	e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO remediation_updates(id,organization_id,task_id,author_id,note) VALUES(gen_random_uuid(),$1,$2,$3,'Evidence uploaded') RETURNING id", orgID(c), c.Param("taskID"), userID(c)).Scan(&updateID)
	if e == nil {
		e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO remediation_evidence(id,organization_id,update_id,artifact_ref,content_digest,task_id,uploaded_by,storage_id,original_filename,content_type,byte_size) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id", orgID(c), updateID, storage, digest, c.Param("taskID"), userID(c), storage, name, kind, len(raw)).Scan(&id)
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "remediation.evidence.upload", "remediation_evidence", id)
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	committed = true
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id, "sha256": digest, "size": len(raw)}})
}

func (a *AuthAPI) taskEvidence(c *gin.Context) {
	if !a.taskVisible(c, c.Param("taskID")) {
		return
	}
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT id,original_filename,content_type,byte_size,content_digest,uploaded_by,created_at FROM remediation_evidence WHERE organization_id=$1 AND task_id=$2 AND storage_id IS NOT NULL ORDER BY created_at DESC,id DESC", orgID(c), c.Param("taskID"))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, name, kind, hash, actor string
		var size int64
		var at any
		if rows.Scan(&id, &name, &kind, &size, &hash, &actor, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "filename": name, "content_type": kind, "size": size, "sha256": hash, "uploaded_by": actor, "created_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}

func (a *AuthAPI) downloadEvidence(c *gin.Context) {
	if !validID(c, "taskID") || !validID(c, "evidenceID") {
		return
	}
	var storage, name, kind, want, assignee string
	var size int64
	e := a.db.QueryRowContext(c.Request.Context(), "SELECT e.storage_id,e.original_filename,e.content_type,e.content_digest,e.byte_size,t.assignee_id FROM remediation_evidence e JOIN remediation_tasks t ON t.organization_id=e.organization_id AND t.id=e.task_id WHERE e.organization_id=$1 AND e.task_id=$2 AND e.id=$3 AND e.storage_id IS NOT NULL", orgID(c), c.Param("taskID"), c.Param("evidenceID")).Scan(&storage, &name, &kind, &want, &size, &assignee)
	if e != nil || (!a.analyst(c) && assignee != userID(c)) {
		fail(c, 404, "NOT_FOUND", "Evidence not found")
		return
	}
	root, e := a.evidenceRoot()
	if e != nil {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	defer root.Close()
	f, e := root.Open(storage)
	if e != nil {
		fail(c, 503, "STORAGE_UNAVAILABLE", "Evidence storage unavailable")
		return
	}
	defer f.Close()
	raw, e := io.ReadAll(io.LimitReader(f, maxEvidenceSize+1))
	if e != nil || int64(len(raw)) != size || len(raw) > maxEvidenceSize {
		fail(c, 503, "INTEGRITY_FAILURE", "Evidence integrity check failed")
		return
	}
	sum := sha256.Sum256(raw)
	if hex.EncodeToString(sum[:]) != want {
		fail(c, 503, "INTEGRITY_FAILURE", "Evidence integrity check failed")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if auditOp(tx, orgID(c), userID(c), "remediation.evidence.download", "remediation_evidence", c.Param("evidenceID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.Header("Content-Type", kind)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", cleanFilename(name)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, kind, raw)
}
