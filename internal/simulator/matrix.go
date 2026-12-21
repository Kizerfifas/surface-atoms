package simulator

import (
	"crypto/rand"
	"main/configs"
	"main/internal/random"
	"math"
	"math/big"
)

type Matrix struct {
	NumOfSSites         int
	NumOfFSites         int
	FreeCellsOfFCenters *random.Map[uint32, CellData]
	FreeCellsOfSCenters *random.Map[uint32, CellData]
	cells               [][]CellData
	consts              configs.Constants
}

// CellData represents the data of an individual cell in the matrix.
// Fields:
// - Id: unique identifier of the cell.
// - X, Y: coordinates of the cell in the matrix.
// - Center: type of center ('S' or 'F') the cell belongs to.
// - IsFree: flag indicating whether the cell is free.
// - AtomId: identifier of the atom present in the cell (if any).
type CellData struct {
	Id     uint32
	X      uint32
	Y      uint32
	Center rune
	IsFree bool
	AtomId int
}

func NewMatrix(consts configs.Constants) *Matrix {
	return &Matrix{
		cells:               [][]CellData{},
		FreeCellsOfSCenters: random.NewRandMap[uint32, CellData](),
		FreeCellsOfFCenters: random.NewRandMap[uint32, CellData](),
		consts:              consts,
	}
}

// Init initializes the matrix with the given size.
// It fills the matrix with data and calculates the number of S- and F-centers.
func (m *Matrix) Init(x, y int, placement string) {
	m.cells = make([][]CellData, x)

	m.NumOfSSites = int(float64(x) * float64(y) * m.consts.Fi)
	m.NumOfFSites = x*y - m.NumOfSSites

	for i := range m.cells {
		m.cells[i] = make([]CellData, y)
		for j := range m.cells[i] {
			cell := CellData{
				Id:     uint32(i*x + (j) + 1),
				X:      uint32(j),
				Y:      uint32(i),
				Center: 'F',
				IsFree: true,
			}
			m.cells[i][j] = cell
			m.FreeCellsOfFCenters.Add(cell.Id, cell)
		}
	}

	if configs.NormalizeCenterPlacement(placement) == "uniform" {
		m.placeSCentersUniform(x, y)
	} else {
		m.placeSCentersRandom(x, y)
	}
}

func (m *Matrix) placeSCentersRandom(x, y int) {
	for range m.NumOfSSites {
		for {
			randomI, _ := rand.Int(rand.Reader, big.NewInt(int64(x)))
			randomJ, _ := rand.Int(rand.Reader, big.NewInt(int64(y)))

			i, j := int(randomI.Int64()), int(randomJ.Int64())
			if m.cells[i][j].Center != 'S' {
				m.markSCenter(i, j)
				break
			}
		}
	}
}

func (m *Matrix) placeSCentersUniform(x, y int) {
	n := m.NumOfSSites
	if n <= 0 {
		return
	}
	spacing := math.Sqrt(float64(x*y) / float64(n))
	step := int(math.Max(1, math.Round(spacing)))
	offset := step / 2
	placed := 0
	for i := 0; i < x && placed < n; i++ {
		for j := 0; j < y && placed < n; j++ {
			if i%step == offset && j%step == offset {
				m.markSCenter(i, j)
				placed++
			}
		}
	}
	for i := 0; i < x && placed < n; i++ {
		for j := 0; j < y && placed < n; j++ {
			if m.cells[i][j].Center != 'S' {
				m.markSCenter(i, j)
				placed++
			}
		}
	}
}

func (m *Matrix) markSCenter(i, j int) {
	if m.cells[i][j].Center == 'S' {
		return
	}
	m.cells[i][j].Center = 'S'
	m.FreeCellsOfSCenters.Add(m.cells[i][j].Id, m.cells[i][j])
	m.FreeCellsOfFCenters.Remove(m.cells[i][j].Id)
}

// SetAtomOnCell places an atom on the cell (x, y) with the given atomId.
// If the cell was free, it is no longer considered free.
func (m *Matrix) SetAtomOnCell(x, y uint32, atomId int) {
	m.cells[y][x].IsFree = false
	m.cells[y][x].AtomId = atomId

	switch m.cells[y][x].Center {
	case 'S':
		m.FreeCellsOfSCenters.Remove(m.cells[y][x].Id)
	case 'F':
		m.FreeCellsOfFCenters.Remove(m.cells[y][x].Id)
	}
}

// ClearCell clears the cell (x, y), removing the atom if present.
// If the cell was already free, it remains free.
func (m *Matrix) ClearCell(x, y uint32) {
	m.cells[y][x].IsFree = true
	m.cells[y][x].AtomId = 0

	switch m.cells[y][x].Center {
	case 'S':
		m.FreeCellsOfSCenters.Add(m.cells[y][x].Id, m.cells[y][x])
	case 'F':
		m.FreeCellsOfFCenters.Add(m.cells[y][x].Id, m.cells[y][x])
	}
}

// GetCellInfo returns information about the cell at (x, y).
func (m *Matrix) GetCellInfo(x, y uint32) CellData {
	return m.cells[y][x]
}

// CountFreeCellsOfFCenters returns the number of free F-centers.
func (m *Matrix) CountFreeCellsOfFCenters() int {
	return m.FreeCellsOfFCenters.Len()
}

// CountFreeCellsOfSCenters returns the number of free S-centers.
func (m *Matrix) CountFreeCellsOfSCenters() int {
	return m.FreeCellsOfSCenters.Len()
}
