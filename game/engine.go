package game

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "github.com/vmihailenco/msgpack/v5"
)

// ObjectState: Struktur dasar untuk benda apa pun yang bisa bergerak
type ObjectState struct {
	ID    string `msgpack:"id"`
	X     int64  `msgpack:"x"`
	Y     int64  `msgpack:"y"`
	Speed int64  `msgpack:"speed"`
	Type  string `msgpack:"type"` // "player", "npc", "wall", "item"
}

// World: Representasi peta atau dunia
type World struct {
	Width  int64
	Height int64
	Bounds bool // Jika true, pemain tidak bisa keluar dari koordinat Width/Height
}

// MoveResult: Hasil dari sebuah upaya pergerakan
type MoveResult struct {
	Success bool
	NewX    int64
	NewY    int64
	Event   string // Misal: "hit_wall", "collect_item"
}

// LogicEngine: Mesin utama pengatur pergerakan
type LogicEngine struct {
	Map World
}

func NewGameEngine(w, h int64) *LogicEngine {
	return &LogicEngine{
		Map: World{Width: w, Height: h, Bounds: true},
	}
}

// CalculateMove: Rumus gerak murni (Tanpa Database)
func (e *LogicEngine) CalculateMove(current ObjectState, direction string) MoveResult {
	nextX, nextY := current.X, current.Y
	dist := current.Speed
	if dist == 0 { dist = 1 } // Kecepatan minimal

	switch direction {
	case "NORTH", "UP":    nextY += dist
	case "SOUTH", "DOWN":  nextY -= dist
	case "EAST", "RIGHT":  nextX += dist
	case "WEST", "LEFT":   nextX -= dist
	}

	// 🚩 RUMUS COLLISION (Batas Peta)
	if e.Map.Bounds {
		if nextX < 0 || nextX > e.Map.Width || nextY < 0 || nextY > e.Map.Height {
			return MoveResult{Success: false, NewX: current.X, NewY: current.Y, Event: "out_of_bounds"}
		}
	}

	return MoveResult{Success: true, NewX: nextX, NewY: nextY, Event: "moved"}
}

// ResolveCollision: Logika jika dua benda bertemu di titik yang sama
func (e *LogicEngine) ResolveCollision(objA, objB ObjectState) string {
	if objA.X == objB.X && objA.Y == objB.Y {
		if objB.Type == "wall" { return "blocked" }
		if objB.Type == "item" { return "pickup" }
	}
	return "clear"
}

// GenerateStateHash: Mengubah kondisi pemain menjadi Hash Anchor
func GenerateStateHash(obj ObjectState, inv Inventory) (string, error) {
    // 1. Gabungkan data Posisi dan Tas menjadi satu struktur ringkas
    stateSummary := struct {
        Obj ObjectState `msgpack:"o"`
        Inv Inventory   `msgpack:"i"`
    }{
        Obj: obj,
        Inv: inv,
    }

    // 2. Serialisasi dengan Msgpack (Sangat efisien dan konsisten)
    data, err := msgpack.Marshal(stateSummary)
    if err != nil {
        return "", fmt.Errorf("❌ Gagal merangkum state: %v", err)
    }

    // 3. Hitung Hash SHA-256
    hash := sha256.Sum256(data)
    
    // 4. Kembalikan dalam bentuk String Hex (Siap di-anchor)
    return hex.EncodeToString(hash[:]), nil
}
