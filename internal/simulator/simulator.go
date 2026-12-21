package simulator

import (
	"cmp"
	"container/list"
	"fmt"
	"log"
	"log/slog"
	"main/configs"
	"main/internal/graphic_plotter"
	randomx "main/internal/random"
	"main/internal/scheme"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
)

type Simulator struct {
	cfg                   configs.Config
	matrix                *Matrix
	atomsController       *SurfaceAtomsController
	infoCollector         *InfoCollector
	temperature           int
	simulationTime        float64
	currentSimulationTime float64
	meta                  map[string]SimulationMeta
	elems                 []string
	graphicPlotter        *graphic_plotter.GraphicPlotter

	// [elementName][parameterName]Values
	elementValues         map[string]map[string]*Values
	stableIterationsCount int

	// BKL catalog: event types and rate bindings (from scheme YAML or defaults).
	bklEvents []scheme.EventDef
	// Loaded kinetic scheme (for preset expansion in lambda_expr).
	kineticScheme *scheme.Scheme

	lastSnapshotTime     float64
	stoppedByQuasiSteady bool
}

type Values struct {
	Values *list.List
	Total  float64
}

func NewValues() *Values {
	return &Values{
		Values: list.New(),
		Total:  0,
	}
}

func NewSimulator(cfg configs.Config, temperature int, simulationTime float64) *Simulator {
	cfg.ApplyDerivedSiteDensities()
	configs.WarnIfDensityInconsistent(cfg)

	matrix := NewMatrix(cfg.Constants)
	matrix.Init(cfg.Simulating.MatrixLenX, cfg.Simulating.MatrixLenY, cfg.Simulating.CenterPlacement)

	atomsController := NewSurfaceAtomsController(cfg.Simulating.MatrixLenX, cfg.Simulating.MatrixLenY, matrix, cfg.Elements)

	var (
		meta          = make(map[string]SimulationMeta)
		elems         = make([]string, 0, len(cfg.Elements))
		combinedAtom  *string
		bklEvents     = scheme.DefaultEvents()
		kineticScheme *scheme.Scheme
	)

	if cfg.SchemePath != "" {
		sch, err := scheme.Load(cfg.SchemePath)
		if err != nil {
			log.Fatalf("load scheme %q: %v", cfg.SchemePath, err)
		}
		kineticScheme = sch
		bklEvents = sch.BKLEvents()
		for _, element := range cfg.Elements {
			m, err := FillFromScheme(sch, element, cfg.Constants, float64(temperature))
			if err != nil {
				log.Fatalf("scheme eval for element %q: %v", element.Name, err)
			}
			meta[element.Name] = m
			elems = append(elems, element.Name)
		}
	} else {
		for _, element := range cfg.Elements {
			meta[element.Name] = Fill(element, cfg.Constants, float64(temperature))
			elems = append(elems, element.Name)
		}
	}

	if len(elems) > 1 {
		combinedName := GetCombinedAtomName(cfg.Elements)
		combinedAtom = &combinedName
	}

	startTime := time.Now().Format("2006-01-02 15_04_05")
	dirName := fmt.Sprintf("result %s T%dK", startTime, temperature)
	err := os.Mkdir(dirName, 0755)
	if err != nil {
		log.Fatal(err)
	}

	excelFileName := fmt.Sprintf("result_%s_T%dK.xlsx", startTime, temperature)
	infoCollector, err := NewInfoCollector(
		dirName+string(os.PathSeparator)+excelFileName,
		cfg.Simulating.FloatPrecision,
		cfg.Elements,
		combinedAtom,
	)
	if err != nil {
		log.Fatal(err)
	}

	graphicsFileName := fmt.Sprintf("result_%s_T%dK.html", startTime, temperature)
	graphicPlotter := graphic_plotter.New(
		dirName+string(os.PathSeparator)+excelFileName,
		dirName+string(os.PathSeparator)+graphicsFileName,
		fmt.Sprintf("T%dK", temperature),
		cfg.Simulating.GraphicsToPlot)

	return &Simulator{
		cfg:                   cfg,
		matrix:                matrix,
		atomsController:       atomsController,
		temperature:           temperature,
		simulationTime:        simulationTime,
		infoCollector:         infoCollector,
		graphicPlotter:        graphicPlotter,
		meta:                  meta,
		elems:                 elems,
		elementValues:         make(map[string]map[string]*Values),
		stableIterationsCount: 0,
		bklEvents:             bklEvents,
		kineticScheme:         kineticScheme,
	}
}

func GetCombinedAtomName(elements []configs.Element) string {
	slices.SortFunc(elements, func(a, b configs.Element) int {
		return cmp.Compare(a.Sort, b.Sort)
	})

	names := make([]string, len(elements))
	for i, element := range elements {
		names[i] = element.Name
	}

	return strings.Join(names, "")
}

// Simulate - function that simulates the processes of adsorption, diffusion, recombination, and desorption of atoms on a surface.
// It uses the Monte Carlo algorithm to determine which process will occur in the next step.
// Then, it selects a randomx atom to participate in this process.
// If the process is adsorption, the atom will be placed in a cell if it is free.
// If the process is desorption, the atom will be removed from the cell if it was present.
// If the process is diffusion, the atom will move to a randomx cell if it is free.
// Every 10% of the simulation, progress information will be displayed.
// Additionally, every 10% of the simulation, data will be recorded in an Excel file.
// PhysicalTime returns accumulated simulated physical time after Simulate (or during tests).
func (s *Simulator) PhysicalTime() float64 {
	return s.currentSimulationTime
}

// StoppedByQuasiSteady reports whether the last Simulate ended early due to quasi-steady detection.
func (s *Simulator) StoppedByQuasiSteady() bool {
	return s.stoppedByQuasiSteady
}

// LastRecordedSnapshotTime is the physical time of the last Excel snapshot row (0 if none).
func (s *Simulator) LastRecordedSnapshotTime() float64 {
	return s.lastSnapshotTime
}

func (s *Simulator) Simulate() {
	startTime := time.Now()

	progressInterval := s.simulationTime * 0.1
	excelWriteInterval := ExcelLogInterval(s.simulationTime, s.cfg.Simulating.LogPercent)

	nextProgressTime := progressInterval
	nextExcelWriteTime := excelWriteInterval

	progressCount := 1
	for s.currentSimulationTime <= s.simulationTime {
		if s.currentSimulationTime >= nextProgressTime && progressCount <= 10 {
			currentPercent := progressCount * 10
			slog.Info(fmt.Sprintf("Simulated %d%%", currentPercent), "physical time", s.currentSimulationTime, "time", time.Since(startTime))
			nextProgressTime += progressInterval
			progressCount++
		}

		eventType, elementName, spendTime := s.getProcess()
		s.currentSimulationTime += spendTime
		s.infoCollector.ElapsedTime += spendTime

		if eventType != "" {
			s.executeEvent(eventType, elementName, s.meta[elementName])
		}

		if s.currentSimulationTime >= nextExcelWriteTime {
			s.recordSnapshot()

			if s.checkQuasiSteadyState() {
				s.stoppedByQuasiSteady = true
				slog.Info("Quasi-steady state reached",
					"physical_time", s.currentSimulationTime,
					"elapsed_time", time.Since(startTime),
					"stable_iterations", s.stableIterationsCount,
					"checked_parameters", s.cfg.Simulating.CheckParameters)
				break
			}

			nextExcelWriteTime += excelWriteInterval
		}
	}

	if !s.stoppedByQuasiSteady && s.currentSimulationTime > s.lastSnapshotTime {
		s.recordSnapshot()
	}

	err := s.graphicPlotter.Plot()
	if err != nil {
		slog.Error("plot error", "err", err)
	}
}

// ExcelLogInterval returns the physical time between Excel/HTML snapshot rows for a run.
// logPercent is the fraction of total simulated time between snapshots (0.1 means 10%; see README).
func ExcelLogInterval(simulationTime, logPercent float64) float64 {
	return simulationTime * logPercent / 100
}

func (s *Simulator) recordSnapshot() {
	s.infoCollector.ElapsedTime = s.currentSimulationTime
	total := InfoWithCombinedAtoms{}

	var elementName string
	for elementName = range s.meta {
		info := s.infoCollector.Info[elementName]
		info.AtomsOnSurface = s.atomsController.AtomsOnFCenters[elementName].Len() + s.atomsController.AtomsOnSCenters[elementName].Len()
		info.Density = float64(info.AtomsOnSurface) / (float64(s.atomsController.MatrixLimitX) * float64(s.atomsController.MatrixLimitY))
		info.DensityF = float64(s.atomsController.AtomsOnFCenters[elementName].Len()) / (float64(s.matrix.NumOfFSites))
		info.DensityS = float64(s.atomsController.AtomsOnSCenters[elementName].Len()) / (float64(s.matrix.NumOfSSites))

		s.infoCollector.Info[elementName] = info

		total.AtomsOnSurface += info.AtomsOnSurface
		total.AdsorbedAtoms += info.AdsorbedAtoms
		total.DesorbedAtoms += info.DesorbedAtoms
		total.RecombEr += info.RecombEr
		total.RecombLhF += info.RecombLhF
		total.RecombLhS += info.RecombLhS
		total.SumDiffusionHops += info.SumDiffusionHops
		total.TerminalAtomCount += info.TerminalAtomCount
	}
	if total.TerminalAtomCount > 0 {
		total.MeanDiffusionHops = float64(total.SumDiffusionHops) / float64(total.TerminalAtomCount)
	}

	total.Density = float64(len(s.atomsController.AtomsOnSurface)) / (float64(s.atomsController.MatrixLimitX) * float64(s.atomsController.MatrixLimitY))
	total.DensityF = float64(s.atomsController.AtomsOnFCenters.Len()) / (float64(s.matrix.NumOfFSites))
	total.DensityS = float64(s.atomsController.AtomsOnSCenters.Len()) / (float64(s.matrix.NumOfSSites))
	total.CombinedAtomsOnSurface = s.infoCollector.TotalInfo.CombinedAtomsOnSurface

	s.infoCollector.TotalInfo = total
	s.infoCollector.WriteInfo()
	s.lastSnapshotTime = s.currentSimulationTime
}

func (s *Simulator) getProcess() (eventType string, elementName string, processTime float64) {
	totalLambda := 0.0
	type processInfo struct {
		probability float64
		elementName string
		eventType   string
	}
	processes := make([]processInfo, 0, len(s.meta)*len(s.bklEvents))

	for name, meta := range s.meta {
		for _, ev := range s.bklEvents {
			lambda := s.calcEventLambda(ev, name, meta)
			if lambda <= 0 {
				continue
			}
			totalLambda += lambda
			processes = append(processes, processInfo{
				probability: lambda,
				elementName: name,
				eventType:   scheme.NormalizeEventType(ev.EventType),
			})
		}
	}

	if totalLambda <= 0 {
		return "", "", 0
	}

	// Calculate probabilities relative to total lambda
	for i := range processes {
		processes[i].probability = processes[i].probability / totalLambda
	}

	// Sort processes by probability
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].probability < processes[j].probability
	})

	randomNumber := randomx.Float64()
	spentTime := CalcTime(totalLambda)

	cumulativeProbability := 0.0
	for _, proc := range processes {
		cumulativeProbability += proc.probability
		if randomNumber <= cumulativeProbability {
			return proc.eventType, proc.elementName, spentTime
		}
	}

	return "", "", 0
}

func (s *Simulator) adsorbAtom(center rune, elementName string) {
	var freeCells *randomx.Map[uint32, CellData]

	switch center {
	case 'S':
		freeCells = s.matrix.FreeCellsOfSCenters
	case 'F':
		freeCells = s.matrix.FreeCellsOfFCenters
	}

	cellId, cellData, exist := freeCells.Random()
	if !exist {
		slog.Error("no free cells", "cell_id", cellId)
		return
	}

	atom := Atom{
		X:              cellData.X,
		Y:              cellData.Y,
		OccupiedCentre: cellData.Center,
		ElementName:    elementName,
	}

	info := s.infoCollector.Info[elementName]
	info.AdsorbedAtoms += 1
	s.infoCollector.Info[elementName] = info

	s.atomsController.AddAtomOnSurface(atom)
}

func (s *Simulator) recordTerminalHops(atom Atom) {
	info := s.infoCollector.Info[atom.ElementName]
	info.TerminalAtomCount++
	info.SumDiffusionHops += atom.DiffusionHops
	if info.TerminalAtomCount > 0 {
		info.MeanDiffusionHops = float64(info.SumDiffusionHops) / float64(info.TerminalAtomCount)
	}
	s.infoCollector.Info[atom.ElementName] = info
}

func (s *Simulator) desorbAtom(center rune, elementName string) {
	var atoms *randomx.Map[int, Atom]

	switch center {
	case 'S':
		atoms = s.atomsController.AtomsOnSCenters[elementName]
	case 'F':
		atoms = s.atomsController.AtomsOnFCenters[elementName]
	}

	cellId, atom, exist := atoms.Random()
	if !exist {
		slog.Error("no occupied cells", "cell_id", cellId)
		return
	}

	info := s.infoCollector.Info[elementName]
	info.DesorbedAtoms += 1
	s.infoCollector.Info[elementName] = info

	s.recordTerminalHops(atom)
	s.atomsController.RemoveAtomFromSurface(atom.Id)
}

// RecombEr implements Eley–Rideal at S-sites: removes a surface atom of elementName from S;
// gas partner species for mixed-molecule stats is chosen by atom-flux shares (pickGasSpeciesForER).

// pickGasSpeciesForER selects the plasma gas species for Eley–Rideal pairing:
// probability proportional to each element's atom flux Φ (same Φ as in adsorption rates).
func (s *Simulator) pickGasSpeciesForER() string {
	if len(s.elems) == 1 {
		return s.elems[0]
	}
	total := 0.0
	fluxes := make([]float64, len(s.elems))
	for i, name := range s.elems {
		fluxes[i] = s.meta[name].atomFlux
		total += fluxes[i]
	}
	if total <= 0 {
		return s.elems[randomx.Int(len(s.elems))]
	}
	r := randomx.Float64() * total
	for i, name := range s.elems {
		r -= fluxes[i]
		if r <= 0 {
			return name
		}
	}
	return s.elems[len(s.elems)-1]
}

func (s *Simulator) RecombEr(elementName string) {
	info := s.infoCollector.Info[elementName]
	info.RecombEr += 1
	s.infoCollector.Info[elementName] = info

	gasSpecies := s.pickGasSpeciesForER()
	if gasSpecies != elementName {
		s.infoCollector.TotalInfo.CombinedAtomsOnSurface++
	}
	s.desorbAtom('S', elementName)
}

func (s *Simulator) moveRandomAtom(elementName string, meta SimulationMeta) {
	_, atom, exist := s.atomsController.AtomsOnFCenters[elementName].Random()
	if !exist {
		slog.Info("no atoms to move",
			"element_name", elementName,
			"atoms_on_f_centers", s.atomsController.AtomsOnFCenters[elementName].Len(),
			"atoms_on_s_centers", s.atomsController.AtomsOnSCenters[elementName].Len(),
			"surface_atoms", len(s.atomsController.AtomsOnSurface))
		return
	}

	nextX, nextY := s.atomsController.GetNextAtomCoordinates(atom.Id)

	nextCellInfo := s.matrix.GetCellInfo(nextX, nextY)

	atom.DiffusionHops++
	s.atomsController.AtomsOnSurface[atom.Id] = atom

	info := s.infoCollector.Info[elementName]
	switch {
	case nextCellInfo.IsFree:
		s.atomsController.MoveAtom(atom, nextCellInfo)
	case nextCellInfo.Center == 'S' && meta.recombinationProbabilityOnSSite >= randomx.Float64():
		info.DesorbedAtoms += 1
		info.RecombLhS += 1
		s.infoCollector.Info[elementName] = info

		s.recordTerminalHops(atom)
		nextAtom := s.atomsController.AtomsOnSurface[nextCellInfo.AtomId]
		nextElementInfo := s.infoCollector.Info[nextAtom.ElementName]
		nextElementInfo.DesorbedAtoms += 1
		nextElementInfo.RecombLhS += 1
		s.infoCollector.Info[nextAtom.ElementName] = nextElementInfo
		s.recordTerminalHops(nextAtom)

		if IsDifferentAtoms(elementName, nextAtom.ElementName) {
			s.infoCollector.TotalInfo.CombinedAtomsOnSurface++
		}

		s.atomsController.RemoveAtomFromSurface(atom.Id)
		s.atomsController.RemoveAtomFromSurface(nextCellInfo.AtomId)
	case nextCellInfo.Center == 'F' && meta.recombinationProbabilityOnFSite >= randomx.Float64():
		info.DesorbedAtoms += 1
		info.RecombLhF += 1
		s.infoCollector.Info[elementName] = info

		s.recordTerminalHops(atom)
		nextAtom := s.atomsController.AtomsOnSurface[nextCellInfo.AtomId]
		nextElementInfo := s.infoCollector.Info[nextAtom.ElementName]
		nextElementInfo.DesorbedAtoms += 1
		nextElementInfo.RecombLhF += 1
		s.infoCollector.Info[nextAtom.ElementName] = nextElementInfo
		s.recordTerminalHops(nextAtom)

		if IsDifferentAtoms(elementName, nextAtom.ElementName) {
			s.infoCollector.TotalInfo.CombinedAtomsOnSurface++
		}

		s.atomsController.RemoveAtomFromSurface(atom.Id)
		s.atomsController.RemoveAtomFromSurface(nextCellInfo.AtomId)
	default:
		if s.cfg.Simulating.EffectiveBlockedHop() == configs.BlockedHopStay {
			s.infoCollector.Info[elementName] = info
			return
		}
		s.recordTerminalHops(atom)
		s.atomsController.RemoveAtomFromSurface(atom.Id)

		info.DesorbedAtoms += 1
		s.infoCollector.Info[elementName] = info
	}
	return
}

func IsDifferentAtoms(a string, b string) bool {
	return a != b
}

func (s *Simulator) checkQuasiSteadyState() bool {
	if !s.cfg.Simulating.StopOnQuasiSteady || len(s.cfg.Simulating.CheckParameters) == 0 {
		return false
	}

	isStable := true

	for elementName := range s.meta {
		info := s.infoCollector.Info[elementName]

		if s.elementValues[elementName] == nil {
			s.elementValues[elementName] = make(map[string]*Values)
		}

		for _, param := range s.cfg.Simulating.CheckParameters {
			var currentValue float64

			switch param.Name {
			case "density":
				currentValue = info.Density
			case "densityF":
				currentValue = info.DensityF
			case "densityS":
				currentValue = info.DensityS
			case "atomsOnSurface":
				currentValue = float64(info.AtomsOnSurface)

			default:
				slog.Warn("unknown parameter for quasi-steady check", "parameter", param)
				continue
			}

			values, exists := s.elementValues[elementName][param.Name]
			if !exists {
				s.elementValues[elementName][param.Name] = NewValues()
				isStable = false
				continue
			}

			var relativeChange float64
			if values.Values.Len() == param.ValuesWindowSize {
				meanValue := values.Total / float64(values.Values.Len())
				relativeChange = math.Abs((currentValue - meanValue) / meanValue)

				// Remove oldest value
				oldestElement := values.Values.Back()
				if oldestElement != nil {
					oldestValue := oldestElement.Value.(float64)
					values.Total -= oldestValue
					values.Values.Remove(oldestElement)
				}
				values.Values.PushFront(currentValue)
				values.Total += currentValue
				s.elementValues[elementName][param.Name] = values

			} else {
				relativeChange = 1.0
				values.Values.PushFront(currentValue)
				values.Total += currentValue
				s.elementValues[elementName][param.Name] = values
			}

			if relativeChange > param.Tolerance/100.0 {
				isStable = false
			}

		}
	}

	if isStable {
		s.stableIterationsCount++
	} else {
		s.stableIterationsCount = 0
	}

	return s.stableIterationsCount >= s.cfg.Simulating.RequiredStableChecks
}
