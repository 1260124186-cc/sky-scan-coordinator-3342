package domain

// ProcessingProfile captures reproducibility settings for a signal processing run.
type ProcessingProfile struct {
	ProfileID              string  `json:"profile_id"`
	ProfileName            string  `json:"profile_name"`
	ProfileVersion         string  `json:"profile_version"`
	ObservationID          string  `json:"observation_id"`
	ProcessorName          string  `json:"processor_name"`
	ProcessorBuild         string  `json:"processor_build"`
	RuntimeName            string  `json:"runtime_name"`
	RuntimeVersion         string  `json:"runtime_version"`
	HostArchitecture       string  `json:"host_architecture"`
	OperatingSystem        string  `json:"operating_system"`
	InputFormat            string  `json:"input_format"`
	OutputFormat           string  `json:"output_format"`
	InputSampleRateKHz     float64 `json:"input_sample_rate_khz"`
	OutputSampleRateKHz    float64 `json:"output_sample_rate_khz"`
	InputChannels          int     `json:"input_channels"`
	OutputChannels         int     `json:"output_channels"`
	ChannelSelection       string  `json:"channel_selection"`
	FrequencyShiftHz       float64 `json:"frequency_shift_hz"`
	PhaseCorrectionRadians float64 `json:"phase_correction_radians"`
	DelayCorrectionNS      float64 `json:"delay_correction_ns"`
	GainCorrectionDB       float64 `json:"gain_correction_db"`
	BaselineRemoval        string  `json:"baseline_removal"`
	SmoothingKernel        string  `json:"smoothing_kernel"`
	SmoothingWidth         int     `json:"smoothing_width"`
	DecimationFactor       int     `json:"decimation_factor"`
	InterpolationMethod    string  `json:"interpolation_method"`
	WindowFunction         string  `json:"window_function"`
	WindowParameter        float64 `json:"window_parameter"`
	ThresholdMethod        string  `json:"threshold_method"`
	ThresholdValue         float64 `json:"threshold_value"`
	RfiRemovalMethod       string  `json:"rfi_removal_method"`
	RfiSensitivity         float64 `json:"rfi_sensitivity"`
	DetrendMethod          string  `json:"detrend_method"`
	NormalizationMethod    string  `json:"normalization_method"`
	PeakMethod             string  `json:"peak_method"`
	PeakSensitivity        float64 `json:"peak_sensitivity"`
	ExpectedDriftRate      float64 `json:"expected_drift_rate"`
	MaximumDriftRate       float64 `json:"maximum_drift_rate"`
	QualityGate            string  `json:"quality_gate"`
	QualityGateVersion     string  `json:"quality_gate_version"`
	Deterministic          bool    `json:"deterministic"`
	RandomSeed             int64   `json:"random_seed"`
	WorkingDirectory       string  `json:"working_directory"`
	InputDigest            string  `json:"input_digest"`
	OutputDigest           string  `json:"output_digest"`
	LogDigest              string  `json:"log_digest"`
	ConfigDigest           string  `json:"config_digest"`
	StartedAt              string  `json:"started_at"`
	CompletedAt            string  `json:"completed_at"`
}

// StationReadiness records the preflight state collected before a receiver becomes active.
type StationReadiness struct {
	CheckID             string  `json:"check_id"`
	ObservationID       string  `json:"observation_id"`
	StationID           string  `json:"station_id"`
	ReceiverID          string  `json:"receiver_id"`
	AntennaID           string  `json:"antenna_id"`
	CheckedAt           string  `json:"checked_at"`
	CheckedBy           string  `json:"checked_by"`
	CheckVersion        string  `json:"check_version"`
	NetworkReachable    bool    `json:"network_reachable"`
	StorageReachable    bool    `json:"storage_reachable"`
	ClockSynchronized   bool    `json:"clock_synchronized"`
	ReceiverEnabled     bool    `json:"receiver_enabled"`
	AntennaEnabled      bool    `json:"antenna_enabled"`
	TrackingEnabled     bool    `json:"tracking_enabled"`
	CoolingEnabled      bool    `json:"cooling_enabled"`
	PowerStable         bool    `json:"power_stable"`
	FirmwareCompatible  bool    `json:"firmware_compatible"`
	DriverCompatible    bool    `json:"driver_compatible"`
	FrequencyLocked     bool    `json:"frequency_locked"`
	ReferenceLocked     bool    `json:"reference_locked"`
	DiskFreeBytes       int64   `json:"disk_free_bytes"`
	DiskRequiredBytes   int64   `json:"disk_required_bytes"`
	NetworkLatencyMS    float64 `json:"network_latency_ms"`
	NetworkLossPercent  float64 `json:"network_loss_percent"`
	ClockOffsetNS       float64 `json:"clock_offset_ns"`
	TemperatureC        float64 `json:"temperature_c"`
	VoltageV            float64 `json:"voltage_v"`
	WindMetersPerSecond float64 `json:"wind_meters_per_second"`
	VisibilityClass     string  `json:"visibility_class"`
	InterferenceClass   string  `json:"interference_class"`
	PointingState       string  `json:"pointing_state"`
	SlewState           string  `json:"slew_state"`
	CalibrationState    string  `json:"calibration_state"`
	CaptureState        string  `json:"capture_state"`
	FailureCode         string  `json:"failure_code"`
	FailureMessage      string  `json:"failure_message"`
	Remediation         string  `json:"remediation"`
	RetryRecommended    bool    `json:"retry_recommended"`
	NextCheckAt         string  `json:"next_check_at"`
	Approved            bool    `json:"approved"`
	ApprovedBy          string  `json:"approved_by"`
	ApprovalNote        string  `json:"approval_note"`
	InspectionURI       string  `json:"inspection_uri"`
	InspectionDigest    string  `json:"inspection_digest"`
	EnvironmentDigest   string  `json:"environment_digest"`
	ConfigurationDigest string  `json:"configuration_digest"`
	ReadinessState      string  `json:"readiness_state"`
}

// ObservationNarrative provides the textual context carried alongside a science artifact.
type ObservationNarrative struct {
	NarrativeID             string `json:"narrative_id"`
	ObservationID           string `json:"observation_id"`
	Title                   string `json:"title"`
	Abstract                string `json:"abstract"`
	Objective               string `json:"objective"`
	ScientificContext       string `json:"scientific_context"`
	TargetDescription       string `json:"target_description"`
	InstrumentDescription   string `json:"instrument_description"`
	StationDescription      string `json:"station_description"`
	MethodDescription       string `json:"method_description"`
	CaptureDescription      string `json:"capture_description"`
	ProcessingDescription   string `json:"processing_description"`
	ReviewDescription       string `json:"review_description"`
	QualityDescription      string `json:"quality_description"`
	AnomalyDescription      string `json:"anomaly_description"`
	InterferenceDescription string `json:"interference_description"`
	TimingDescription       string `json:"timing_description"`
	CoverageDescription     string `json:"coverage_description"`
	ResultDescription       string `json:"result_description"`
	Conclusion              string `json:"conclusion"`
	Followup                string `json:"followup"`
	Limitations             string `json:"limitations"`
	Assumptions             string `json:"assumptions"`
	References              string `json:"references"`
	Glossary                string `json:"glossary"`
	OperatorNote            string `json:"operator_note"`
	ReviewerNote            string `json:"reviewer_note"`
	MaintainerNote          string `json:"maintainer_note"`
	DataStewardNote         string `json:"data_steward_note"`
	CreatedBy               string `json:"created_by"`
	CreatedAt               string `json:"created_at"`
	UpdatedBy               string `json:"updated_by"`
	UpdatedAt               string `json:"updated_at"`
	Language                string `json:"language"`
	Audience                string `json:"audience"`
	Visibility              string `json:"visibility"`
	Revision                int    `json:"revision"`
	RevisionReason          string `json:"revision_reason"`
	ApprovalState           string `json:"approval_state"`
	ApprovedBy              string `json:"approved_by"`
	ApprovedAt              string `json:"approved_at"`
	PublicationState        string `json:"publication_state"`
	PublicationURI          string `json:"publication_uri"`
	ContentDigest           string `json:"content_digest"`
	RenderedDigest          string `json:"rendered_digest"`
	TemplateVersion         string `json:"template_version"`
	SourceRevision          string `json:"source_revision"`
	Sensitivity             string `json:"sensitivity"`
}

type ProvenanceToken struct {
	Value  string `json:"value"`
	Issuer string `json:"issuer"`
}
