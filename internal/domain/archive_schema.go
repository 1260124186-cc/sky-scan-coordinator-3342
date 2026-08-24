package domain

// ArchiveRecord describes the immutable metadata emitted when a session is sealed.
type ArchiveRecord struct {
	ArchiveID           string  `json:"archive_id"`
	ObservationID       string  `json:"observation_id"`
	ArchiveName         string  `json:"archive_name"`
	ArchiveVersion      string  `json:"archive_version"`
	ArchiveState        string  `json:"archive_state"`
	ArchiveReason       string  `json:"archive_reason"`
	CreatedAt           string  `json:"created_at"`
	SealedAt            string  `json:"sealed_at"`
	ExpiresAt           string  `json:"expires_at"`
	Owner               string  `json:"owner"`
	Custodian           string  `json:"custodian"`
	Collection          string  `json:"collection"`
	Program             string  `json:"program"`
	Target              string  `json:"target"`
	Band                string  `json:"band"`
	FrameCount          int     `json:"frame_count"`
	ReviewCount         int     `json:"review_count"`
	AcceptedReviewCount int     `json:"accepted_review_count"`
	QualityScore        float64 `json:"quality_score"`
	SignalMedian        float64 `json:"signal_median"`
	SignalDeviation     float64 `json:"signal_deviation"`
	LargestGapSeconds   float64 `json:"largest_gap_seconds"`
	StationCount        int     `json:"station_count"`
	Format              string  `json:"format"`
	Schema              string  `json:"schema"`
	Encoding            string  `json:"encoding"`
	Compression         string  `json:"compression"`
	StorageURI          string  `json:"storage_uri"`
	ReplicaURI          string  `json:"replica_uri"`
	ContentHash         string  `json:"content_hash"`
	HashAlgorithm       string  `json:"hash_algorithm"`
	Signature           string  `json:"signature"`
	Signer              string  `json:"signer"`
	SignatureAlgorithm  string  `json:"signature_algorithm"`
	LegalHold           bool    `json:"legal_hold"`
	RetentionClass      string  `json:"retention_class"`
	RetentionDays       int     `json:"retention_days"`
	Classification      string  `json:"classification"`
	ExportedBy          string  `json:"exported_by"`
	ExportTool          string  `json:"export_tool"`
}

// QualityLedger keeps the individual components that lead to a published score.
type QualityLedger struct {
	ObservationID          string  `json:"observation_id"`
	CalculationID          string  `json:"calculation_id"`
	CalculationVersion     string  `json:"calculation_version"`
	CalculatedAt           string  `json:"calculated_at"`
	FrameCoverageScore     float64 `json:"frame_coverage_score"`
	SignalStrengthScore    float64 `json:"signal_strength_score"`
	SignalConsistencyScore float64 `json:"signal_consistency_score"`
	TimingScore            float64 `json:"timing_score"`
	ReviewScore            float64 `json:"review_score"`
	StationDiversityScore  float64 `json:"station_diversity_score"`
	InterferencePenalty    float64 `json:"interference_penalty"`
	GapPenalty             float64 `json:"gap_penalty"`
	DropPenalty            float64 `json:"drop_penalty"`
	ClipPenalty            float64 `json:"clip_penalty"`
	CoverageThreshold      float64 `json:"coverage_threshold"`
	SignalThreshold        float64 `json:"signal_threshold"`
	StabilityThreshold     float64 `json:"stability_threshold"`
	TimingThreshold        float64 `json:"timing_threshold"`
	ReviewThreshold        float64 `json:"review_threshold"`
	SealThreshold          float64 `json:"seal_threshold"`
	RawScore               float64 `json:"raw_score"`
	BoundedScore           float64 `json:"bounded_score"`
	Readiness              bool    `json:"readiness"`
	BlockingReason         string  `json:"blocking_reason"`
	AdvisoryReason         string  `json:"advisory_reason"`
	EvidenceVersion        string  `json:"evidence_version"`
	FrameDigest            string  `json:"frame_digest"`
	ReviewDigest           string  `json:"review_digest"`
	RuleDigest             string  `json:"rule_digest"`
	CalculatorHost         string  `json:"calculator_host"`
	CalculatorBuild        string  `json:"calculator_build"`
	TraceID                string  `json:"trace_id"`
	RequestID              string  `json:"request_id"`
	OperatorOverride       bool    `json:"operator_override"`
	OverrideReason         string  `json:"override_reason"`
	Approver               string  `json:"approver"`
	SecondApprover         string  `json:"second_approver"`
	ApprovalState          string  `json:"approval_state"`
}

// CaptureDiagnostics stores machine-facing checks emitted while decoding a frame batch.
type CaptureDiagnostics struct {
	ObservationID        string `json:"observation_id"`
	BatchID              string `json:"batch_id"`
	StationID            string `json:"station_id"`
	ReceiverID           string `json:"receiver_id"`
	DecoderID            string `json:"decoder_id"`
	DecoderBuild         string `json:"decoder_build"`
	InputURI             string `json:"input_uri"`
	OutputURI            string `json:"output_uri"`
	InputBytes           int64  `json:"input_bytes"`
	OutputBytes          int64  `json:"output_bytes"`
	ReadDurationMS       int    `json:"read_duration_ms"`
	DecodeDurationMS     int    `json:"decode_duration_ms"`
	ValidateDurationMS   int    `json:"validate_duration_ms"`
	WriteDurationMS      int    `json:"write_duration_ms"`
	QueueDurationMS      int    `json:"queue_duration_ms"`
	TotalDurationMS      int    `json:"total_duration_ms"`
	InputChecksum        string `json:"input_checksum"`
	OutputChecksum       string `json:"output_checksum"`
	ChecksumAlgorithm    string `json:"checksum_algorithm"`
	FramesDecoded        int    `json:"frames_decoded"`
	FramesAccepted       int    `json:"frames_accepted"`
	FramesRejected       int    `json:"frames_rejected"`
	SamplesRead          int64  `json:"samples_read"`
	SamplesDropped       int64  `json:"samples_dropped"`
	SamplesClipped       int64  `json:"samples_clipped"`
	MalformedPackets     int    `json:"malformed_packets"`
	DisplacedPackets     int    `json:"displaced_packets"`
	DuplicatePackets     int    `json:"duplicate_packets"`
	TimingWarnings       int    `json:"timing_warnings"`
	FrequencyWarnings    int    `json:"frequency_warnings"`
	PowerWarnings        int    `json:"power_warnings"`
	InterferenceWarnings int    `json:"interference_warnings"`
	TemperatureWarnings  int    `json:"temperature_warnings"`
	StorageWarnings      int    `json:"storage_warnings"`
	NetworkWarnings      int    `json:"network_warnings"`
	DiagnosticState      string `json:"diagnostic_state"`
	FailureClass         string `json:"failure_class"`
	FailureDetail        string `json:"failure_detail"`
	Retryable            bool   `json:"retryable"`
	RetryAfterSeconds    int    `json:"retry_after_seconds"`
}

// ObservationSchedule captures the requested timing constraints supplied by the science team.
type ObservationSchedule struct {
	ScheduleID               string  `json:"schedule_id"`
	ObservationID            string  `json:"observation_id"`
	RequestedStart           string  `json:"requested_start"`
	RequestedEnd             string  `json:"requested_end"`
	EarliestStart            string  `json:"earliest_start"`
	LatestEnd                string  `json:"latest_end"`
	Timezone                 string  `json:"timezone"`
	DurationSeconds          int     `json:"duration_seconds"`
	SetupSeconds             int     `json:"setup_seconds"`
	TeardownSeconds          int     `json:"teardown_seconds"`
	ReferenceSeconds         int     `json:"reference_seconds"`
	SlewSeconds              int     `json:"slew_seconds"`
	WarmupSeconds            int     `json:"warmup_seconds"`
	CooldownSeconds          int     `json:"cooldown_seconds"`
	Priority                 string  `json:"priority"`
	Flexibility              string  `json:"flexibility"`
	RequiredStation          string  `json:"required_station"`
	BackupStation            string  `json:"backup_station"`
	RequiredReceiver         string  `json:"required_receiver"`
	RequiredAntenna          string  `json:"required_antenna"`
	MinimumElevation         float64 `json:"minimum_elevation"`
	MaximumWind              float64 `json:"maximum_wind"`
	MaximumInterference      string  `json:"maximum_interference"`
	MinimumVisibility        string  `json:"minimum_visibility"`
	ReferenceTarget          string  `json:"reference_target"`
	ReferenceIntervalSeconds int     `json:"reference_interval_seconds"`
	ApprovalState            string  `json:"approval_state"`
	ApprovedBy               string  `json:"approved_by"`
	ApprovalTime             string  `json:"approval_time"`
	DispatchState            string  `json:"dispatch_state"`
	DispatchTime             string  `json:"dispatch_time"`
	CancellationState        string  `json:"cancellation_state"`
	CancellationReason       string  `json:"cancellation_reason"`
	RescheduleCount          int     `json:"reschedule_count"`
	LastRescheduledAt        string  `json:"last_rescheduled_at"`
	Notes                    string  `json:"notes"`
	CreatedBy                string  `json:"created_by"`
	UpdatedBy                string  `json:"updated_by"`
	CreatedAt                string  `json:"created_at"`
	UpdatedAt                string  `json:"updated_at"`
}
