package domain

// ReceiverProfile describes a physical receiver used by an observing station.
type ReceiverProfile struct {
	ID                   string  `json:"id"`
	StationID            string  `json:"station_id"`
	Manufacturer         string  `json:"manufacturer"`
	Model                string  `json:"model"`
	SerialNumber         string  `json:"serial_number"`
	Band                 string  `json:"band"`
	CenterFrequencyMHz   float64 `json:"center_frequency_mhz"`
	BandwidthMHz         float64 `json:"bandwidth_mhz"`
	SampleRateKHz        float64 `json:"sample_rate_khz"`
	Polarization         string  `json:"polarization"`
	GainDB               float64 `json:"gain_db"`
	NoiseFigureDB        float64 `json:"noise_figure_db"`
	ReferenceClock       string  `json:"reference_clock"`
	ClockAccuracyPPB     float64 `json:"clock_accuracy_ppb"`
	TemperatureC         float64 `json:"temperature_c"`
	VoltageV             float64 `json:"voltage_v"`
	FirmwareVersion      string  `json:"firmware_version"`
	DriverVersion        string  `json:"driver_version"`
	AntennaID            string  `json:"antenna_id"`
	AntennaAzimuth       float64 `json:"antenna_azimuth"`
	AntennaElevation     float64 `json:"antenna_elevation"`
	CableDelayNS         float64 `json:"cable_delay_ns"`
	FilterName           string  `json:"filter_name"`
	FilterSlopeDB        float64 `json:"filter_slope_db"`
	PreampEnabled        bool    `json:"preamp_enabled"`
	AttenuationDB        float64 `json:"attenuation_db"`
	CalibrationReference string  `json:"calibration_reference"`
	CalibrationDate      string  `json:"calibration_date"`
	HealthState          string  `json:"health_state"`
	OperatorNote         string  `json:"operator_note"`
}

type StationProfile struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Latitude           float64 `json:"latitude"`
	Longitude          float64 `json:"longitude"`
	AltitudeMeters     float64 `json:"altitude_meters"`
	TimeSource         string  `json:"time_source"`
	NetworkAddress     string  `json:"network_address"`
	SiteCode           string  `json:"site_code"`
	Region             string  `json:"region"`
	MaintenanceContact string  `json:"maintenance_contact"`
	PowerState         string  `json:"power_state"`
	CoolingState       string  `json:"cooling_state"`
	WeatherClass       string  `json:"weather_class"`
	SkyVisibility      string  `json:"sky_visibility"`
	InterferenceLevel  string  `json:"interference_level"`
	LocalOscillator    string  `json:"local_oscillator"`
	DataLink           string  `json:"data_link"`
	StoragePath        string  `json:"storage_path"`
	RetentionClass     string  `json:"retention_class"`
	Active             bool    `json:"active"`
}

type AntennaGeometry struct {
	AntennaID                string  `json:"antenna_id"`
	MountType                string  `json:"mount_type"`
	DiameterMeters           float64 `json:"diameter_meters"`
	FocalLengthMeters        float64 `json:"focal_length_meters"`
	AzimuthDegrees           float64 `json:"azimuth_degrees"`
	ElevationDegrees         float64 `json:"elevation_degrees"`
	AzimuthRate              float64 `json:"azimuth_rate"`
	ElevationRate            float64 `json:"elevation_rate"`
	PointingOffsetAzimuth    float64 `json:"pointing_offset_azimuth"`
	PointingOffsetElevation  float64 `json:"pointing_offset_elevation"`
	WindLimitMetersPerSecond float64 `json:"wind_limit_meters_per_second"`
	SurfaceAccuracyMM        float64 `json:"surface_accuracy_mm"`
	Enabled                  bool    `json:"enabled"`
}
