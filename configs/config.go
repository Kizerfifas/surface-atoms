package configs

import (
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Simulating Simulating `json:"simulating"`
	Constants  Constants  `json:"consts"`
	Elements   []Element  `json:"elements"`
	// SchemePath is optional path to a YAML kinetic scheme (variant A). If empty, legacy Fill() is used.
	SchemePath string `json:"schemePath"`
}

type Simulating struct {
	// Percentage of steps to log into an Excel file
	LogPercent     float64         `json:"logPercent"`
	MatrixLenX     int             `json:"matrixLenX"`
	MatrixLenY     int             `json:"matrixLenY"`
	GraphicsToPlot []GraphicToPlot `json:"graphicsToPlot"`
	// number of decimals in Excel
	FloatPrecision       int              `json:"floatPrecision"`
	StopOnQuasiSteady    bool             `json:"stopOnQuasiSteady"`
	RequiredStableChecks int              `json:"requiredStableChecks"`
	CheckParameters      []CheckParameter `json:"checkParameters"` // ["density", "densityF", "densityS"]
	// CenterPlacement: random (default) or uniform S-centre sub-lattice.
	CenterPlacement string `json:"centerPlacement"`
	// BlockedHop: when diffusion targets an occupied cell and L–H does not occur — "desorb" (default) removes the moving atom; "stay" leaves it on the source cell.
	BlockedHop string `json:"blockedHop"`
}

type CheckParameter struct {
	Name             string  `json:"name"`
	Tolerance        float64 `json:"tolerance"`
	ValuesWindowSize int     `json:"valuesWindowSize"`
}

type Element struct {
	Name      string  `json:"name"`
	Mass      float64 `json:"mass"`
	Edes      float64 `json:"edes"`
	Edif      float64 `json:"edif"`
	Vdes      float64 `json:"vdes"`
	Vdif      float64 `json:"vdif"`
	Er        float64  `json:"er"`
	Erlh      float64  `json:"erlh"`
	ErlhS     *float64 `json:"erlhS,omitempty"`
	ErlhF     *float64 `json:"erlhF,omitempty"`
	StickF    *float64 `json:"stickF,omitempty"`
	StickS    *float64 `json:"stickS,omitempty"`
	AgDensity float64  `json:"agDensity"`
	Sort      uint8    `json:"sort"`
}

type GraphicToPlot struct {
	XAxis string `json:"xAxis"`
	YAxis string `json:"yAxis"`
}
type Constants struct {
	FDensity float64 `json:"fDensity"`
	Fi       float64 `json:"fi"`
	SDensity float64 `json:"sDensity"`
	// DeriveSiteDensitiesFromFi: when true, set sDensity=fi×(f+s) and fDensity=(1−fi)×(f+s) at load (sum unchanged).
	DeriveSiteDensitiesFromFi bool `json:"deriveSiteDensitiesFromFi"`
}

func New() (Config, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider("./config.yaml"), yaml.Parser()); err != nil {
		return Config{}, err
	}

	var configStruct Config
	if err := k.UnmarshalWithConf("", &configStruct, koanf.UnmarshalConf{Tag: "json"}); err != nil {
		return Config{}, err
	}

	if err := configStruct.Validate(); err != nil {
		return Config{}, err
	}

	return configStruct, nil
}
