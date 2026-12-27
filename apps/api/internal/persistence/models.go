package persistence

import (
	"encoding/json"
	"time"
)

// Models map the versioned SQL schema. AutoMigrate is deliberately not used.

type Organization struct {
	ID        string    `gorm:"column:id;primaryKey"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (Organization) TableName() string { return "organizations" }

type User struct {
	ID           string    `gorm:"column:id;primaryKey"`
	Email        string    `gorm:"column:email"`
	PasswordHash string    `gorm:"column:password_hash"`
	Active       bool      `gorm:"column:active"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

func (User) TableName() string { return "users" }

type OrganizationMember struct {
	OrganizationID string `gorm:"column:organization_id;primaryKey"`
	UserID         string `gorm:"column:user_id;primaryKey"`
	Active         bool   `gorm:"column:active"`
}

func (OrganizationMember) TableName() string { return "organization_members" }

type Role struct {
	ID   string `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (Role) TableName() string { return "roles" }

type Permission struct {
	ID   string `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (Permission) TableName() string { return "permissions" }

type RolePermission struct {
	RoleID       string `gorm:"column:role_id;primaryKey"`
	PermissionID string `gorm:"column:permission_id;primaryKey"`
}

func (RolePermission) TableName() string { return "role_permissions" }

type MemberRole struct {
	OrganizationID string `gorm:"column:organization_id;primaryKey"`
	UserID         string `gorm:"column:user_id;primaryKey"`
	RoleID         string `gorm:"column:role_id;primaryKey"`
}

func (MemberRole) TableName() string { return "member_roles" }

type Session struct {
	ID        string     `gorm:"column:id;primaryKey"`
	UserID    string     `gorm:"column:user_id"`
	TokenHash string     `gorm:"column:token_hash"`
	ExpiresAt time.Time  `gorm:"column:expires_at"`
	RevokedAt *time.Time `gorm:"column:revoked_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

func (Session) TableName() string { return "sessions" }

type Asset struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	Name           string    `gorm:"column:name"`
	Kind           string    `gorm:"column:kind"`
	Status         string    `gorm:"column:status"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Asset) TableName() string { return "assets" }

type Target struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	AssetID        string    `gorm:"column:asset_id"`
	Name           string    `gorm:"column:name"`
	BaseURL        string    `gorm:"column:base_url"`
	Status         string    `gorm:"column:status"`
	Version        int       `gorm:"column:version"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Target) TableName() string { return "targets" }

type TargetScope struct {
	ID               string    `gorm:"column:id;primaryKey"`
	OrganizationID   string    `gorm:"column:organization_id"`
	TargetID         string    `gorm:"column:target_id"`
	ScopeSpec        string    `gorm:"column:scope_spec"`
	AuthorizationRef string    `gorm:"column:authorization_ref"`
	ValidFrom        time.Time `gorm:"column:valid_from"`
	ValidUntil       time.Time `gorm:"column:valid_until"`
}

func (TargetScope) TableName() string { return "target_scopes" }

type Assessment struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	TargetID       string    `gorm:"column:target_id"`
	ScopeID        string    `gorm:"column:scope_id"`
	Status         string    `gorm:"column:status"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Assessment) TableName() string { return "assessments" }

type AssessmentRun struct {
	ID             string     `gorm:"column:id;primaryKey"`
	OrganizationID string     `gorm:"column:organization_id"`
	AssessmentID   string     `gorm:"column:assessment_id"`
	TargetID       string     `gorm:"column:target_id"`
	RunKind        string     `gorm:"column:run_kind"`
	Status         string     `gorm:"column:status"`
	SourceTool     string     `gorm:"column:source_tool"`
	SourceVersion  *string    `gorm:"column:source_version"`
	StartedAt      *time.Time `gorm:"column:started_at"`
	FinishedAt     *time.Time `gorm:"column:finished_at"`
}

func (AssessmentRun) TableName() string { return "assessment_runs" }

type AssessmentResult struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	RunID          string    `gorm:"column:run_id"`
	TargetID       string    `gorm:"column:target_id"`
	ArtifactRef    string    `gorm:"column:artifact_ref"`
	ContentDigest  string    `gorm:"column:content_digest"`
	ParserVersion  string    `gorm:"column:parser_version"`
	ReceivedAt     time.Time `gorm:"column:received_at"`
}

func (AssessmentResult) TableName() string { return "assessment_results" }

type VulnerabilityDefinition struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	Namespace      string    `gorm:"column:namespace"`
	Identifier     string    `gorm:"column:identifier"`
	Title          string    `gorm:"column:title"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (VulnerabilityDefinition) TableName() string { return "vulnerability_definitions" }

type Finding struct {
	ID                        string    `gorm:"column:id;primaryKey"`
	OrganizationID            string    `gorm:"column:organization_id"`
	TargetID                  string    `gorm:"column:target_id"`
	VulnerabilityDefinitionID string    `gorm:"column:vulnerability_definition_id"`
	Title                     string    `gorm:"column:title"`
	AffectedEndpoint          string    `gorm:"column:affected_endpoint"`
	FingerprintVersion        string    `gorm:"column:fingerprint_version"`
	Fingerprint               string    `gorm:"column:fingerprint"`
	Status                    string    `gorm:"column:status"`
	Severity                  *string   `gorm:"column:severity"`
	FirstSeenAt               time.Time `gorm:"column:first_seen_at"`
	LastSeenAt                time.Time `gorm:"column:last_seen_at"`
	Version                   int       `gorm:"column:version"`
}

func (Finding) TableName() string { return "findings" }

type FindingOccurrence struct {
	ID              string    `gorm:"column:id;primaryKey"`
	OrganizationID  string    `gorm:"column:organization_id"`
	FindingID       string    `gorm:"column:finding_id"`
	TargetID        string    `gorm:"column:target_id"`
	ResultID        string    `gorm:"column:result_id"`
	SourceRecordKey string    `gorm:"column:source_record_key"`
	ObservedAt      time.Time `gorm:"column:observed_at"`
	EvidenceRef     *string   `gorm:"column:evidence_ref"`
}

func (FindingOccurrence) TableName() string { return "finding_occurrences" }

type VulnerabilityReference struct {
	ID             string `gorm:"column:id;primaryKey"`
	OrganizationID string `gorm:"column:organization_id"`
	FindingID      string `gorm:"column:finding_id"`
	ReferenceType  string `gorm:"column:reference_type"`
	ReferenceValue string `gorm:"column:reference_value"`
}

func (VulnerabilityReference) TableName() string { return "vulnerability_references" }

type RiskAssessment struct {
	ID                 string    `gorm:"column:id;primaryKey"`
	OrganizationID     string    `gorm:"column:organization_id"`
	FindingID          string    `gorm:"column:finding_id"`
	AssessedBy         string    `gorm:"column:assessed_by"`
	CVSSVersion        *string   `gorm:"column:cvss_version"`
	CVSSVector         *string   `gorm:"column:cvss_vector"`
	CVSSScore          *float64  `gorm:"column:cvss_score"`
	MethodologyVersion string    `gorm:"column:methodology_version"`
	AssessedAt         time.Time `gorm:"column:assessed_at"`
}

func (RiskAssessment) TableName() string { return "risk_assessments" }

type RiskFactorValue struct {
	ID               string     `gorm:"column:id;primaryKey"`
	OrganizationID   string     `gorm:"column:organization_id"`
	RiskAssessmentID string     `gorm:"column:risk_assessment_id"`
	FactorKey        string     `gorm:"column:factor_key"`
	ValueText        *string    `gorm:"column:value_text"`
	Source           string     `gorm:"column:source"`
	ObservedAt       *time.Time `gorm:"column:observed_at"`
}

func (RiskFactorValue) TableName() string { return "risk_factor_values" }

type MLModel struct {
	ID                   string `gorm:"column:id;primaryKey"`
	ModelName            string `gorm:"column:model_name"`
	ModelVersion         string `gorm:"column:model_version"`
	FeatureSchemaVersion string `gorm:"column:feature_schema_version"`
	ArtifactDigest       string `gorm:"column:artifact_digest"`
}

func (MLModel) TableName() string { return "ml_models" }

type MLPrediction struct {
	ID                 string           `gorm:"column:id;primaryKey"`
	OrganizationID     string           `gorm:"column:organization_id"`
	RiskAssessmentID   string           `gorm:"column:risk_assessment_id"`
	FindingID          string           `gorm:"column:finding_id"`
	ModelID            string           `gorm:"column:model_id"`
	RequestID          string           `gorm:"column:request_id"`
	FeatureSnapshot    json.RawMessage  `gorm:"column:feature_snapshot"`
	PredictedPriority  string           `gorm:"column:predicted_priority"`
	Confidence         *float64         `gorm:"column:confidence"`
	ClassProbabilities *json.RawMessage `gorm:"column:class_probabilities"`
	PredictedAt        time.Time        `gorm:"column:predicted_at"`
}

func (MLPrediction) TableName() string { return "ml_predictions" }

type PriorityDecision struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	FindingID      string    `gorm:"column:finding_id"`
	PredictionID   *string   `gorm:"column:prediction_id"`
	DecidedBy      string    `gorm:"column:decided_by"`
	Priority       string    `gorm:"column:priority"`
	Reason         string    `gorm:"column:reason"`
	DecidedAt      time.Time `gorm:"column:decided_at"`
}

func (PriorityDecision) TableName() string { return "priority_decisions" }

type RemediationTask struct {
	ID             string     `gorm:"column:id;primaryKey"`
	OrganizationID string     `gorm:"column:organization_id"`
	FindingID      string     `gorm:"column:finding_id"`
	AssigneeID     string     `gorm:"column:assignee_id"`
	Status         string     `gorm:"column:status"`
	DueAt          *time.Time `gorm:"column:due_at"`
	Version        int        `gorm:"column:version"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
}

func (RemediationTask) TableName() string { return "remediation_tasks" }

type RemediationTaskAssessmentRun struct {
	OrganizationID string    `gorm:"column:organization_id;primaryKey"`
	TaskID         string    `gorm:"column:task_id;primaryKey"`
	RunID          string    `gorm:"column:run_id;primaryKey"`
	FindingID      string    `gorm:"column:finding_id"`
	TargetID       string    `gorm:"column:target_id"`
	RunKind        string    `gorm:"column:run_kind"`
	CoverageNote   string    `gorm:"column:coverage_note"`
	LinkedAt       time.Time `gorm:"column:linked_at"`
}

func (RemediationTaskAssessmentRun) TableName() string { return "remediation_task_assessment_runs" }

type RemediationUpdate struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	TaskID         string    `gorm:"column:task_id"`
	AuthorID       string    `gorm:"column:author_id"`
	Note           string    `gorm:"column:note"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (RemediationUpdate) TableName() string { return "remediation_updates" }

type RemediationEvidence struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	UpdateID       string    `gorm:"column:update_id"`
	ArtifactRef    string    `gorm:"column:artifact_ref"`
	ContentDigest  string    `gorm:"column:content_digest"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (RemediationEvidence) TableName() string { return "remediation_evidence" }

type Verification struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	FindingID      string    `gorm:"column:finding_id"`
	TargetID       string    `gorm:"column:target_id"`
	TaskID         string    `gorm:"column:task_id"`
	RunID          string    `gorm:"column:run_id"`
	ResultID       string    `gorm:"column:result_id"`
	EvidenceRef    string    `gorm:"column:evidence_ref"`
	EvidenceDigest string    `gorm:"column:evidence_digest"`
	VerifiedBy     string    `gorm:"column:verified_by"`
	Outcome        string    `gorm:"column:outcome"`
	Rationale      string    `gorm:"column:rationale"`
	VerifiedAt     time.Time `gorm:"column:verified_at"`
}

func (Verification) TableName() string { return "verifications" }

type FindingStatusHistory struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	FindingID      string    `gorm:"column:finding_id"`
	ActorID        string    `gorm:"column:actor_id"`
	FromStatus     *string   `gorm:"column:from_status"`
	ToStatus       string    `gorm:"column:to_status"`
	Reason         *string   `gorm:"column:reason"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (FindingStatusHistory) TableName() string { return "finding_status_history" }

type AuditLog struct {
	ID             string    `gorm:"column:id;primaryKey"`
	OrganizationID string    `gorm:"column:organization_id"`
	ActorID        *string   `gorm:"column:actor_id"`
	SystemActor    *string   `gorm:"column:system_actor"`
	Action         string    `gorm:"column:action"`
	ObjectType     string    `gorm:"column:object_type"`
	ObjectID       *string   `gorm:"column:object_id"`
	RequestID      *string   `gorm:"column:request_id"`
	Outcome        string    `gorm:"column:outcome"`
	OccurredAt     time.Time `gorm:"column:occurred_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }

type OutboxEvent struct {
	ID             string          `gorm:"column:id;primaryKey"`
	OrganizationID string          `gorm:"column:organization_id"`
	EventType      string          `gorm:"column:event_type"`
	AggregateID    string          `gorm:"column:aggregate_id"`
	Payload        json.RawMessage `gorm:"column:payload"`
	CreatedAt      time.Time       `gorm:"column:created_at"`
	DeliveredAt    *time.Time      `gorm:"column:delivered_at"`
}

func (OutboxEvent) TableName() string { return "outbox_events" }
