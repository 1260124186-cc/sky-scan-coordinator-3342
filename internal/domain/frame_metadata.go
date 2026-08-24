package domain

// FrameMetadata records decoder-side details without changing the signal-frame workflow.
type FrameMetadata struct {
	FrameID                 string  `json:"frame_id"`
	ObservationID           string  `json:"observation_id"`
	StationID               string  `json:"station_id"`
	ReceiverID              string  `json:"receiver_id"`
	Sequence                int     `json:"sequence"`
	CaptureStart            string  `json:"capture_start"`
	CaptureEnd              string  `json:"capture_end"`
	ArrivalTime             string  `json:"arrival_time"`
	DecoderVersion          string  `json:"decoder_version"`
	Codec                   string  `json:"codec"`
	ByteLayout              string  `json:"byte_layout"`
	SampleType              string  `json:"sample_type"`
	ChannelCount            int     `json:"channel_count"`
	ChannelWidthKHz         float64 `json:"channel_width_khz"`
	FirstChannelMHz         float64 `json:"first_channel_mhz"`
	LastChannelMHz          float64 `json:"last_channel_mhz"`
	IntegrationMilliseconds int     `json:"integration_milliseconds"`
	SampleCount             int     `json:"sample_count"`
	DroppedSamples          int     `json:"dropped_samples"`
	ClippedSamples          int     `json:"clipped_samples"`
	NoiseEstimate           float64 `json:"noise_estimate"`
	PeakAmplitude           float64 `json:"peak_amplitude"`
	BaselineAmplitude       float64 `json:"baseline_amplitude"`
	DynamicRange            float64 `json:"dynamic_range"`
	RfiFraction             float64 `json:"rfi_fraction"`
	TimingOffsetNS          float64 `json:"timing_offset_ns"`
	FrequencyOffsetHz       float64 `json:"frequency_offset_hz"`
	PhaseOffsetRadians      float64 `json:"phase_offset_radians"`
	Polarization            string  `json:"polarization"`
	DataQuality             string  `json:"data_quality"`
	DecoderNote             string  `json:"decoder_note"`
	SourceURI               string  `json:"source_uri"`
	ContentLength           int64   `json:"content_length"`
	Checksum                string  `json:"checksum"`
	ChecksumAlgorithm       string  `json:"checksum_algorithm"`
	StorageTier             string  `json:"storage_tier"`
	ReplicaCount            int     `json:"replica_count"`
	ProcessingState         string  `json:"processing_state"`
	ProcessingLatencyMS     int     `json:"processing_latency_ms"`
	ValidationState         string  `json:"validation_state"`
}

type ReviewEvidence struct {
	ReviewID               string  `json:"review_id"`
	ObservationID          string  `json:"observation_id"`
	Reviewer               string  `json:"reviewer"`
	Role                   string  `json:"role"`
	Decision               string  `json:"decision"`
	Confidence             float64 `json:"confidence"`
	CoverageAssessment     string  `json:"coverage_assessment"`
	SignalAssessment       string  `json:"signal_assessment"`
	TimingAssessment       string  `json:"timing_assessment"`
	InterferenceAssessment string  `json:"interference_assessment"`
	StationAssessment      string  `json:"station_assessment"`
	AnomalyAssessment      string  `json:"anomaly_assessment"`
	RecheckRequested       bool    `json:"recheck_requested"`
	RecheckScope           string  `json:"recheck_scope"`
	ReviewerNote           string  `json:"reviewer_note"`
	ReviewedAt             string  `json:"reviewed_at"`
	EvidenceURI            string  `json:"evidence_uri"`
	EvidenceHash           string  `json:"evidence_hash"`
	SecondReviewer         string  `json:"second_reviewer"`
	SecondReviewState      string  `json:"second_review_state"`
}
