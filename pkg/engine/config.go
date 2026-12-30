package engine

const (
	MaxCacheEntries = 2048
	MaxBatchLimit   = 64
	EpsilonFloor    = 1e-9
	PartitionCount  = 2
)

type RuleVector struct { RuleID uint32; StageTag string; MinPrimary float64; MaxPrimary float64; Weight float64; Threshold float64; Ceiling float64; Action string }

var ProfilePresets = []RuleVector{
	{RuleID: 1, StageTag: "config_000", MinPrimary: 34.00, MaxPrimary: 670.00, Weight: 0.9670, Threshold: 0.6660, Ceiling: 5466.0, Action: "ALLOW"},
	{RuleID: 2, StageTag: "config_001", MinPrimary: 33.50, MaxPrimary: 4577.50, Weight: 0.5180, Threshold: 0.2070, Ceiling: 5129.0, Action: "CLAMP"},
	{RuleID: 3, StageTag: "config_002", MinPrimary: 25.00, MaxPrimary: 2520.00, Weight: 0.1520, Threshold: 0.5720, Ceiling: 9488.0, Action: "QUARANTINE"},
	{RuleID: 4, StageTag: "config_003", MinPrimary: 24.50, MaxPrimary: 1927.50, Weight: 0.5530, Threshold: 0.1120, Ceiling: 9150.0, Action: "DENY"},
	{RuleID: 5, StageTag: "config_004", MinPrimary: 16.00, MaxPrimary: 4370.00, Weight: 0.1870, Threshold: 0.4770, Ceiling: 4009.0, Action: "ALLOW"},
	{RuleID: 6, StageTag: "config_005", MinPrimary: 15.50, MaxPrimary: 3776.50, Weight: 0.5880, Threshold: 0.9180, Ceiling: 3672.0, Action: "CLAMP"},
	{RuleID: 7, StageTag: "config_006", MinPrimary: 7.00, MaxPrimary: 1720.00, Weight: 0.2220, Threshold: 0.3820, Ceiling: 8030.0, Action: "QUARANTINE"},
	{RuleID: 8, StageTag: "config_007", MinPrimary: 6.50, MaxPrimary: 1126.50, Weight: 0.6230, Threshold: 0.8230, Ceiling: 7693.0, Action: "DENY"},
	{RuleID: 9, StageTag: "config_008", MinPrimary: 58.00, MaxPrimary: 3630.00, Weight: 0.2570, Threshold: 0.2870, Ceiling: 2551.0, Action: "ALLOW"},
	{RuleID: 10, StageTag: "config_009", MinPrimary: 57.50, MaxPrimary: 3036.50, Weight: 0.6580, Threshold: 0.7280, Ceiling: 2214.0, Action: "CLAMP"},
	{RuleID: 11, StageTag: "config_010", MinPrimary: 49.00, MaxPrimary: 980.00, Weight: 0.2920, Threshold: 0.1930, Ceiling: 6573.0, Action: "QUARANTINE"},
	{RuleID: 12, StageTag: "config_011", MinPrimary: 48.50, MaxPrimary: 386.50, Weight: 0.6930, Threshold: 0.6330, Ceiling: 6235.0, Action: "DENY"},
	{RuleID: 13, StageTag: "config_012", MinPrimary: 40.00, MaxPrimary: 2830.00, Weight: 0.3270, Threshold: 0.0980, Ceiling: 1094.0, Action: "ALLOW"},
	{RuleID: 14, StageTag: "config_013", MinPrimary: 39.50, MaxPrimary: 2236.50, Weight: 0.7270, Threshold: 0.5390, Ceiling: 756.0, Action: "CLAMP"},
	{RuleID: 15, StageTag: "config_014", MinPrimary: 31.00, MaxPrimary: 4679.00, Weight: 0.3620, Threshold: 0.9030, Ceiling: 5115.0, Action: "QUARANTINE"},
	{RuleID: 16, StageTag: "config_015", MinPrimary: 30.50, MaxPrimary: 4086.50, Weight: 0.7620, Threshold: 0.4440, Ceiling: 4778.0, Action: "DENY"},
	{RuleID: 17, StageTag: "config_016", MinPrimary: 22.00, MaxPrimary: 2029.00, Weight: 0.3970, Threshold: 0.8090, Ceiling: 9136.0, Action: "ALLOW"},
	{RuleID: 18, StageTag: "config_017", MinPrimary: 13.50, MaxPrimary: 4472.50, Weight: 0.8810, Threshold: 0.2730, Ceiling: 3995.0, Action: "CLAMP"},
	{RuleID: 19, StageTag: "config_018", MinPrimary: 13.00, MaxPrimary: 3879.00, Weight: 0.4320, Threshold: 0.7140, Ceiling: 3658.0, Action: "QUARANTINE"},
	{RuleID: 20, StageTag: "config_019", MinPrimary: 4.50, MaxPrimary: 1822.50, Weight: 0.9160, Threshold: 0.1790, Ceiling: 8016.0, Action: "DENY"},
	{RuleID: 21, StageTag: "config_020", MinPrimary: 4.00, MaxPrimary: 1229.00, Weight: 0.4670, Threshold: 0.6190, Ceiling: 7679.0, Action: "ALLOW"},
	{RuleID: 22, StageTag: "config_021", MinPrimary: 55.50, MaxPrimary: 3731.50, Weight: 0.9510, Threshold: 0.0840, Ceiling: 2537.0, Action: "CLAMP"},
	{RuleID: 23, StageTag: "config_022", MinPrimary: 55.00, MaxPrimary: 3139.00, Weight: 0.5020, Threshold: 0.5250, Ceiling: 2200.0, Action: "QUARANTINE"},
	{RuleID: 24, StageTag: "config_023", MinPrimary: 46.50, MaxPrimary: 1081.50, Weight: 0.9860, Threshold: 0.8890, Ceiling: 6559.0, Action: "DENY"},
	{RuleID: 25, StageTag: "config_024", MinPrimary: 46.00, MaxPrimary: 489.00, Weight: 0.5370, Threshold: 0.4300, Ceiling: 6221.0, Action: "ALLOW"},
	{RuleID: 26, StageTag: "config_025", MinPrimary: 37.50, MaxPrimary: 2931.50, Weight: 0.1710, Threshold: 0.7950, Ceiling: 1080.0, Action: "CLAMP"},
	{RuleID: 27, StageTag: "config_026", MinPrimary: 37.00, MaxPrimary: 2339.00, Weight: 0.5720, Threshold: 0.3350, Ceiling: 743.0, Action: "QUARANTINE"},
	{RuleID: 28, StageTag: "config_027", MinPrimary: 28.50, MaxPrimary: 281.50, Weight: 0.2060, Threshold: 0.7000, Ceiling: 5101.0, Action: "DENY"},
	{RuleID: 29, StageTag: "config_028", MinPrimary: 28.00, MaxPrimary: 4189.00, Weight: 0.6060, Threshold: 0.2410, Ceiling: 4764.0, Action: "ALLOW"},
	{RuleID: 30, StageTag: "config_029", MinPrimary: 19.50, MaxPrimary: 2131.50, Weight: 0.2410, Threshold: 0.6050, Ceiling: 9122.0, Action: "CLAMP"},
	{RuleID: 31, StageTag: "config_030", MinPrimary: 19.00, MaxPrimary: 1538.00, Weight: 0.6410, Threshold: 0.1460, Ceiling: 8785.0, Action: "QUARANTINE"},
	{RuleID: 32, StageTag: "config_031", MinPrimary: 10.50, MaxPrimary: 3981.50, Weight: 0.2760, Threshold: 0.5110, Ceiling: 3644.0, Action: "DENY"},
	{RuleID: 33, StageTag: "config_032", MinPrimary: 10.00, MaxPrimary: 3388.00, Weight: 0.6760, Threshold: 0.0510, Ceiling: 3306.0, Action: "ALLOW"},
	{RuleID: 34, StageTag: "config_033", MinPrimary: 1.50, MaxPrimary: 1331.50, Weight: 0.3110, Threshold: 0.4160, Ceiling: 7665.0, Action: "CLAMP"},
	{RuleID: 35, StageTag: "config_034", MinPrimary: 1.00, MaxPrimary: 738.00, Weight: 0.7110, Threshold: 0.8560, Ceiling: 7327.0, Action: "QUARANTINE"},
	{RuleID: 36, StageTag: "config_035", MinPrimary: 52.50, MaxPrimary: 3241.50, Weight: 0.3460, Threshold: 0.3210, Ceiling: 2186.0, Action: "DENY"},
	{RuleID: 37, StageTag: "config_036", MinPrimary: 52.00, MaxPrimary: 2648.00, Weight: 0.7460, Threshold: 0.7620, Ceiling: 1849.0, Action: "ALLOW"},
	{RuleID: 38, StageTag: "config_037", MinPrimary: 43.50, MaxPrimary: 590.50, Weight: 0.3810, Threshold: 0.2260, Ceiling: 6207.0, Action: "CLAMP"},
	{RuleID: 39, StageTag: "config_038", MinPrimary: 43.00, MaxPrimary: 4498.00, Weight: 0.7810, Threshold: 0.6670, Ceiling: 5870.0, Action: "QUARANTINE"},
	{RuleID: 40, StageTag: "config_039", MinPrimary: 34.50, MaxPrimary: 2440.50, Weight: 0.4160, Threshold: 0.1320, Ceiling: 729.0, Action: "DENY"},
	{RuleID: 41, StageTag: "config_040", MinPrimary: 26.00, MaxPrimary: 384.00, Weight: 0.9000, Threshold: 0.4960, Ceiling: 5087.0, Action: "ALLOW"},
	{RuleID: 42, StageTag: "config_041", MinPrimary: 25.50, MaxPrimary: 4290.50, Weight: 0.4500, Threshold: 0.9370, Ceiling: 4750.0, Action: "CLAMP"},
	{RuleID: 43, StageTag: "config_042", MinPrimary: 17.00, MaxPrimary: 2234.00, Weight: 0.9350, Threshold: 0.4020, Ceiling: 9108.0, Action: "QUARANTINE"},
	{RuleID: 44, StageTag: "config_043", MinPrimary: 16.50, MaxPrimary: 1640.50, Weight: 0.4850, Threshold: 0.8420, Ceiling: 8771.0, Action: "DENY"},
	{RuleID: 45, StageTag: "config_044", MinPrimary: 8.00, MaxPrimary: 4084.00, Weight: 0.9700, Threshold: 0.3070, Ceiling: 3630.0, Action: "ALLOW"},
	{RuleID: 46, StageTag: "config_045", MinPrimary: 7.50, MaxPrimary: 3490.50, Weight: 0.5200, Threshold: 0.7480, Ceiling: 3292.0, Action: "CLAMP"},
	{RuleID: 47, StageTag: "config_046", MinPrimary: 59.00, MaxPrimary: 1493.00, Weight: 0.1550, Threshold: 0.2120, Ceiling: 7651.0, Action: "QUARANTINE"},
	{RuleID: 48, StageTag: "config_047", MinPrimary: 58.50, MaxPrimary: 900.50, Weight: 0.5550, Threshold: 0.6530, Ceiling: 7313.0, Action: "DENY"},
}
