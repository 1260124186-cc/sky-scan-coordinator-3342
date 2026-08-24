package domain

// ObservationManifest carries descriptive context that can travel with an observation export.
type ObservationManifest struct {
	ObservationID               string  `json:"observation_id"`
	ProposalCode                string  `json:"proposal_code"`
	ProgramName                 string  `json:"program_name"`
	PrincipalScientist          string  `json:"principal_scientist"`
	ScienceContact              string  `json:"science_contact"`
	TargetCatalog               string  `json:"target_catalog"`
	TargetCoordinateSystem      string  `json:"target_coordinate_system"`
	RightAscension              string  `json:"right_ascension"`
	Declination                 string  `json:"declination"`
	Epoch                       string  `json:"epoch"`
	RequestedBand               string  `json:"requested_band"`
	RequestedFrequencyMHz       float64 `json:"requested_frequency_mhz"`
	RequestedBandwidthMHz       float64 `json:"requested_bandwidth_mhz"`
	RequestedResolutionKHz      float64 `json:"requested_resolution_khz"`
	RequestedIntegrationSeconds int     `json:"requested_integration_seconds"`
	Priority                    string  `json:"priority"`
	ObservationMode             string  `json:"observation_mode"`
	ScanPattern                 string  `json:"scan_pattern"`
	PointingStrategy            string  `json:"pointing_strategy"`
	ReferenceTarget             string  `json:"reference_target"`
	ReferenceCadenceSeconds     int     `json:"reference_cadence_seconds"`
	RfiStrategy                 string  `json:"rfi_strategy"`
	ExpectedSignalClass         string  `json:"expected_signal_class"`
	ExpectedSignalStrength      float64 `json:"expected_signal_strength"`
	ExpectedDriftRate           float64 `json:"expected_drift_rate"`
	ExpectedDurationSeconds     int     `json:"expected_duration_seconds"`
	CaptureFormat               string  `json:"capture_format"`
	Compression                 string  `json:"compression"`
	ChecksumAlgorithm           string  `json:"checksum_algorithm"`
	ExportLocation              string  `json:"export_location"`
	DataSteward                 string  `json:"data_steward"`
	ReviewPolicy                string  `json:"review_policy"`
	ArchiveClass                string  `json:"archive_class"`
	RetentionDays               int     `json:"retention_days"`
	Confidentiality             string  `json:"confidentiality"`
	CreationSource              string  `json:"creation_source"`
	ChangeTicket                string  `json:"change_ticket"`
	OperatorBrief               string  `json:"operator_brief"`
	SafetyBrief                 string  `json:"safety_brief"`
	CompletionNote              string  `json:"completion_note"`
}

type ExportDescriptor struct {
	Format             string `json:"format"`
	SchemaVersion      string `json:"schema_version"`
	GeneratedAt        string `json:"generated_at"`
	GeneratedBy        string `json:"generated_by"`
	Destination        string `json:"destination"`
	DatasetName        string `json:"dataset_name"`
	DatasetVersion     string `json:"dataset_version"`
	ContentHash        string `json:"content_hash"`
	FrameHash          string `json:"frame_hash"`
	ReviewHash         string `json:"review_hash"`
	SummaryHash        string `json:"summary_hash"`
	Signer             string `json:"signer"`
	SignatureAlgorithm string `json:"signature_algorithm"`
	Signature          string `json:"signature"`
	Compression        string `json:"compression"`
	LineEnding         string `json:"line_ending"`
	CharacterSet       string `json:"character_set"`
	DocumentLanguage   string `json:"document_language"`
	ArtifactClass      string `json:"artifact_class"`
	LifecycleState     string `json:"lifecycle_state"`
}
