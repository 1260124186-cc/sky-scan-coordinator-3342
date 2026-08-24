package store

// RuntimeConfig documents tunable in-memory repository characteristics.
type RuntimeConfig struct {
	RepositoryName               string  `json:"repository_name"`
	ProcessID                    string  `json:"process_id"`
	Region                       string  `json:"region"`
	Host                         string  `json:"host"`
	Address                      string  `json:"address"`
	ReadTimeoutMilliseconds      int     `json:"read_timeout_milliseconds"`
	WriteTimeoutMilliseconds     int     `json:"write_timeout_milliseconds"`
	IdleTimeoutMilliseconds      int     `json:"idle_timeout_milliseconds"`
	MaximumObservations          int     `json:"maximum_observations"`
	MaximumFramesPerObservation  int     `json:"maximum_frames_per_observation"`
	MaximumReviewsPerObservation int     `json:"maximum_reviews_per_observation"`
	MaximumEventsPerObservation  int     `json:"maximum_events_per_observation"`
	SnapshotIntervalSeconds      int     `json:"snapshot_interval_seconds"`
	EventRetentionSeconds        int     `json:"event_retention_seconds"`
	EnableSnapshots              bool    `json:"enable_snapshots"`
	EnableHistory                bool    `json:"enable_history"`
	EnableEventTrim              bool    `json:"enable_event_trim"`
	EnableContentHash            bool    `json:"enable_content_hash"`
	EnableRequestLog             bool    `json:"enable_request_log"`
	EnableMetrics                bool    `json:"enable_metrics"`
	MetricsNamespace             string  `json:"metrics_namespace"`
	HealthProbePath              string  `json:"health_probe_path"`
	APIBasePath                  string  `json:"api_base_path"`
	DefaultBand                  string  `json:"default_band"`
	DefaultWindowSeconds         int     `json:"default_window_seconds"`
	MinimumFrameSignal           float64 `json:"minimum_frame_signal"`
	MaximumFrameSignal           float64 `json:"maximum_frame_signal"`
	AllowedClockSkewSeconds      int     `json:"allowed_clock_skew_seconds"`
	AllowedSequenceGap           int     `json:"allowed_sequence_gap"`
	RequireAcceptedReview        bool    `json:"require_accepted_review"`
	MinimumQualityScore          float64 `json:"minimum_quality_score"`
	ArchiveOnSeal                bool    `json:"archive_on_seal"`
	ExportOnSeal                 bool    `json:"export_on_seal"`
	AuditOnSeal                  bool    `json:"audit_on_seal"`
	LastReloadedAt               string  `json:"last_reloaded_at"`
}
