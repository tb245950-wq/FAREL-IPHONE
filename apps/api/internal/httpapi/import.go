package httpapi

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type importItem struct {
	Source, Identifier, Title, URL, Canonical, Method, Location, Severity, OriginalSeverity, Description, CVSS, Evidence, RecordKey, Context string
	CVE, CWE                                                                                                                                 []string
	Observed                                                                                                                                 time.Time
}

func hashParts(parts ...string) string {
	returnValue := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(returnValue[:])
}
func canonicalURL(raw string) (string, error) {
	if !validHTTPURL(raw) {
		return "", errors.New("unsupported URL")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Opaque != "" || u.Hostname() == "" {
		return "", errors.New("unsupported URL")
	}
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	port := u.Port()
	if port != "" && !((strings.EqualFold(u.Scheme, "http") && port == "80") || (strings.EqualFold(u.Scheme, "https") && port == "443")) {
		host += ":" + port
	}
	out := strings.ToLower(u.Scheme) + "://" + host + u.EscapedPath()
	if u.ForceQuery || u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		out += "#" + u.EscapedFragment()
	}
	return out, nil
}
func validMethod(raw string) bool {
	if len(raw) < 1 || len(raw) > 16 {
		return false
	}
	for _, r := range raw {
		if !(r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}
func sourceRefs(raw json.RawMessage) ([]string, error) {
	var list []string
	if len(raw) == 0 {
		return list, nil
	}
	if json.Unmarshal(raw, &list) != nil {
		var one string
		if json.Unmarshal(raw, &one) != nil || one == "" {
			return nil, errors.New("invalid source reference")
		}
		list = []string{one}
	}
	if len(list) > 32 {
		return nil, errors.New("too many source references")
	}
	for _, ref := range list {
		if !validText(ref, 100) {
			return nil, errors.New("invalid source reference")
		}
	}
	return list, nil
}
func parseReport(format string, raw []byte) ([]importItem, error) {
	out := []importItem{}
	if format == "nuclei-jsonl" {
		scanner := bufio.NewScanner(bytes.NewReader(raw))
		scanner.Buffer(make([]byte, 4096), 1<<20)
		for scanner.Scan() {
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) == 0 {
				continue
			}
			var x struct {
				TemplateID string `json:"template-id"`
				Info       struct {
					Name, Severity, Description string
					Classification              struct {
						CVE  json.RawMessage `json:"cve-id"`
						CWE  json.RawMessage `json:"cwe-id"`
						CVSS json.RawMessage `json:"cvss-score"`
					} `json:"classification"`
				} `json:"info"`
				MatchedAt string `json:"matched-at"`
				Method    string `json:"method"`
				Type      string `json:"type"`
				Matcher   string `json:"matcher-name"`
				Timestamp string `json:"timestamp"`
				Evidence  string `json:"evidence"`
			}
			if json.Unmarshal(line, &x) != nil || !validText(x.TemplateID, 200) || !validText(x.Info.Name, 500) || !validHTTPURL(x.MatchedAt) || !validMethod(strings.ToUpper(x.Method)) || (x.Type != "" && x.Type != "http") {
				return nil, errors.New("unsupported nuclei record")
			}
			at, e := time.Parse(time.RFC3339Nano, x.Timestamp)
			if e != nil {
				return nil, errors.New("missing source time")
			}
			cvss := strings.Trim(string(x.Info.Classification.CVSS), "\"")
			cve, ce := sourceRefs(x.Info.Classification.CVE)
			cwe, we := sourceRefs(x.Info.Classification.CWE)
			if ce != nil || we != nil {
				return nil, errors.New("invalid source reference")
			}
			out = append(out, importItem{Source: "nuclei", Identifier: x.TemplateID, Title: x.Info.Name, URL: x.MatchedAt, Method: strings.ToUpper(x.Method), Location: x.Matcher, Severity: x.Info.Severity, Description: x.Info.Description, CVSS: cvss, Evidence: x.Evidence, CVE: cve, CWE: cwe, Observed: at, RecordKey: hashParts(string(line))})
			if len(out) > 1000 {
				return nil, errors.New("too many records")
			}
		}
		if scanner.Err() != nil {
			return nil, errors.New("invalid jsonl")
		}
	} else if format == "zap-traditional-json" {
		// ZAP's traditional report uses lowercase keys for descriptions and identifiers.
		var root struct {
			Created string `json:"created"`
			Site    []struct {
				Alerts []struct {
					PluginID    string            `json:"pluginid"`
					Name        string            `json:"name"`
					Alert       string            `json:"alert"`
					RiskCode    string            `json:"riskcode"`
					Description string            `json:"desc"`
					CWE         string            `json:"cweid"`
					CVE         string            `json:"cveid"`
					Tags        map[string]string `json:"tags"`
					Instances   []struct {
						URI      string `json:"uri"`
						Method   string `json:"method"`
						Param    string `json:"param"`
						Evidence string `json:"evidence"`
					} `json:"instances"`
				} `json:"alerts"`
			} `json:"site"`
		}
		if json.Unmarshal(raw, &root) != nil || len(root.Site) == 0 {
			return nil, errors.New("unsupported zap report")
		}
		at, e := time.Parse(time.RFC3339Nano, root.Created)
		if e != nil {
			return nil, errors.New("missing report time")
		}
		for _, site := range root.Site {
			for _, alert := range site.Alerts {
				title := alert.Name
				if title == "" {
					title = alert.Alert
				}
				if !validText(alert.PluginID, 200) || !validText(title, 500) || len(alert.Instances) == 0 {
					return nil, errors.New("unsupported zap alert")
				}
				for _, instance := range alert.Instances {
					method := strings.ToUpper(instance.Method)
					if !validHTTPURL(instance.URI) || !validMethod(method) {
						return nil, errors.New("unsupported zap instance")
					}
					cwe := []string{}
					if alert.CWE != "" {
						cwe = []string{alert.CWE}
					}
					cve := []string{}
					if alert.CVE != "" {
						cve = append(cve, alert.CVE)
					}
					for key := range alert.Tags {
						if strings.HasPrefix(strings.ToUpper(key), "CVE-") {
							cve = append(cve, key)
						}
					}
					record, _ := json.Marshal(struct{ ID, URI, Method, Param, Evidence string }{alert.PluginID, instance.URI, method, instance.Param, instance.Evidence})
					out = append(out, importItem{Source: "zap", Identifier: alert.PluginID, Title: title, URL: instance.URI, Method: method, Location: instance.Param, Severity: alert.RiskCode, Description: alert.Description, Evidence: instance.Evidence, CVE: cve, CWE: cwe, Observed: at, RecordKey: hashParts(string(record))})
					if len(out) > 1000 {
						return nil, errors.New("too many records")
					}
				}
			}
		}
	} else {
		return nil, errors.New("unsupported format")
	}
	if len(out) == 0 {
		return nil, errors.New("empty report")
	}
	for i := range out {
		item := &out[i]
		if len(item.Description) > 8192 || len(item.Evidence) > 4096 || len(item.Location) > 200 {
			return nil, errors.New("record too large")
		}
		canon, e := canonicalURL(item.URL)
		if e != nil {
			return nil, e
		}
		item.Canonical = canon
		contextBody, _ := json.Marshal(struct {
			Method   string `json:"method"`
			Location string `json:"location"`
			URL      string `json:"url"`
		}{item.Method, item.Location, canon})
		item.Context = string(contextBody)
		item.OriginalSeverity = item.Severity
		switch item.Source {
		case "nuclei":
			if !map[string]bool{"critical": true, "high": true, "medium": true, "low": true, "informational": true, "unknown": true}[strings.ToLower(item.Severity)] {
				item.Severity = "unknown"
			} else {
				item.Severity = strings.ToLower(item.Severity)
			}
		case "zap":
			code, _ := strconv.Atoi(item.Severity)
			item.Severity = map[int]string{0: "informational", 1: "low", 2: "medium", 3: "high"}[code]
			if item.Severity == "" {
				item.Severity = "unknown"
			}
		}
	}
	return out, nil
}
func (a *AuthAPI) importAssessment(c *gin.Context) {
	if !validID(c, "assessmentID") {
		return
	}
	var in struct{ Format, SourceVersion, ArtifactRef, Report string }
	if !strictBody(c, &in, 2<<20) {
		return
	}
	if len(in.Report) > 1<<20 {
		fail(c, 413, "REPORT_TOO_LARGE", "Report too large")
		return
	}
	if !validText(in.ArtifactRef, 200) || len(in.SourceVersion) > 80 {
		fail(c, 400, "INVALID_INPUT", "Invalid import metadata")
		return
	}
	if in.Format == "zap-traditional-json" && in.SourceVersion == "" {
		var meta struct {
			Version string `json:"@version"`
		}
		if json.Unmarshal([]byte(in.Report), &meta) == nil && len(meta.Version) <= 80 {
			in.SourceVersion = meta.Version
		}
	}
	records, err := parseReport(in.Format, []byte(in.Report))
	if err != nil {
		fail(c, 400, "INVALID_FORMAT", "Unsupported or malformed report")
		return
	}
	seen := map[string]bool{}
	for _, item := range records {
		if seen[item.RecordKey] {
			fail(c, 409, "DUPLICATE_RECORD", "Duplicate source record")
			return
		}
		seen[item.RecordKey] = true
	}
	rawDigest := sha256.Sum256([]byte(in.Report))
	contentDigest := hex.EncodeToString(rawDigest[:])
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var target, scope, assessmentStatus, scopeStatus, activity, boundary, targetStatus string
	var from, until time.Time
	err = tx.QueryRowContext(c.Request.Context(), "SELECT a.target_id,a.scope_id,a.status,s.status,s.activity,s.scope_spec,s.valid_from,s.valid_until,t.status FROM assessments a JOIN target_scopes s ON s.organization_id=a.organization_id AND s.id=a.scope_id AND s.target_id=a.target_id JOIN targets t ON t.organization_id=a.organization_id AND t.id=a.target_id WHERE a.organization_id=$1 AND a.id=$2 FOR UPDATE OF a,s", orgID(c), c.Param("assessmentID")).Scan(&target, &scope, &assessmentStatus, &scopeStatus, &activity, &boundary, &from, &until, &targetStatus)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Assessment not found")
		return
	}
	if scopeStatus != "APPROVED" || activity != "offline_import" || targetStatus != "authorized" || time.Now().Before(from) || !time.Now().Before(until) {
		fail(c, 403, "SCOPE_DENIED", "Approved scope required")
		return
	}
	var previous string
	err = tx.QueryRowContext(c.Request.Context(), "SELECT ar.id FROM assessment_results ar JOIN assessment_runs run ON run.organization_id=ar.organization_id AND run.id=ar.run_id WHERE run.organization_id=$1 AND run.assessment_id=$2 AND ar.content_digest=$3 LIMIT 1", orgID(c), c.Param("assessmentID"), contentDigest).Scan(&previous)
	if err == nil {
		c.JSON(200, gin.H{"status": "ok", "data": gin.H{"result_id": previous, "repeated": true}})
		return
	}
	if err != sql.ErrNoRows {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if assessmentStatus != "draft" {
		fail(c, 409, "INVALID_TRANSITION", "Assessment already completed")
		return
	}
	start, finish := records[0].Observed, records[0].Observed
	for _, item := range records {
		if item.Observed.Before(from) || item.Observed.After(until) || item.Observed.After(time.Now().Add(5*time.Minute)) || !inBoundary(item.URL, boundary) {
			fail(c, 403, "OUT_OF_SCOPE", "Report contains unauthorized record")
			return
		}
		if item.Observed.Before(start) {
			start = item.Observed
		}
		if item.Observed.After(finish) {
			finish = item.Observed
		}
	}
	source := records[0].Source
	for _, item := range records {
		if item.Source != source {
			fail(c, 400, "INVALID_FORMAT", "Mixed source report")
			return
		}
	}
	var runID, resultID string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessment_runs(id,organization_id,assessment_id,target_id,status,source_tool,source_version,started_at,finished_at) VALUES(gen_random_uuid(),$1,$2,$3,'succeeded',$4,$5,$6,$7) RETURNING id", orgID(c), c.Param("assessmentID"), target, source, in.SourceVersion, start, finish).Scan(&runID)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessment_results(id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,'v1') RETURNING id", orgID(c), runID, target, in.ArtifactRef, contentDigest).Scan(&resultID)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	created := 0
	for _, item := range records {
		fp := hashParts("v1", orgID(c), target, item.Source, item.Identifier, item.Method, item.Location, item.Canonical)
		var definitionID, findingID string
		var version int
		_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO vulnerability_definitions(id,organization_id,namespace,identifier,title) VALUES(gen_random_uuid(),$1,$2,$3,$4) ON CONFLICT (organization_id,namespace,identifier) DO NOTHING", orgID(c), item.Source, item.Identifier, item.Title)
		if err != nil {
			break
		}
		err = tx.QueryRowContext(c.Request.Context(), "SELECT id FROM vulnerability_definitions WHERE organization_id=$1 AND namespace=$2 AND identifier=$3", orgID(c), item.Source, item.Identifier).Scan(&definitionID)
		if err != nil {
			break
		}
		err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,'v1',$6,'open',$7,$8,$8) ON CONFLICT (organization_id,target_id,vulnerability_definition_id,affected_endpoint) DO UPDATE SET last_seen_at=greatest(findings.last_seen_at,EXCLUDED.last_seen_at),version=findings.version+1 RETURNING id,version", orgID(c), target, definitionID, item.Title, item.Context, fp, item.Severity, item.Observed).Scan(&findingID, &version)
		if err != nil {
			break
		}
		if version == 1 {
			_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO finding_status_history(id,organization_id,finding_id,actor_id,to_status,reason) VALUES(gen_random_uuid(),$1,$2,$3,'open','offline import')", orgID(c), findingID, userID(c))
			if err != nil {
				break
			}
		}
		cve, _ := json.Marshal(item.CVE)
		cwe, _ := json.Marshal(item.CWE)
		_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at,evidence_ref,source_tool,source_vulnerability_id,source_endpoint,source_method,source_location,original_severity,original_description,original_cvss,original_cve,original_cwe,source_evidence) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)", orgID(c), findingID, target, resultID, item.RecordKey, item.Observed, in.ArtifactRef, item.Source, item.Identifier, item.URL, item.Method, item.Location, item.OriginalSeverity, item.Description, item.CVSS, cve, cwe, item.Evidence)
		if err != nil {
			break
		}
		created++
		for _, ref := range item.CVE {
			if len(ref) > 100 {
				err = errors.New("reference too long")
				break
			}
			_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO vulnerability_references(id,organization_id,finding_id,reference_type,reference_value) VALUES(gen_random_uuid(),$1,$2,'CVE',$3) ON CONFLICT DO NOTHING", orgID(c), findingID, ref)
			if err != nil {
				break
			}
		}
		if err != nil {
			break
		}
		for _, ref := range item.CWE {
			if len(ref) > 100 {
				err = errors.New("reference too long")
				break
			}
			_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO vulnerability_references(id,organization_id,finding_id,reference_type,reference_value) VALUES(gen_random_uuid(),$1,$2,'CWE',$3) ON CONFLICT DO NOTHING", orgID(c), findingID, ref)
			if err != nil {
				break
			}
		}
		if err != nil {
			break
		}
	}
	if err != nil {
		fail(c, 409, "IMPORT_REJECTED", "Report could not be imported")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE assessments SET status='completed' WHERE organization_id=$1 AND id=$2 AND status='draft'", orgID(c), c.Param("assessmentID")); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "assessment.import", "assessment", c.Param("assessmentID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"run_id": runID, "result_id": resultID, "occurrences": created, "repeated": false}})
}
