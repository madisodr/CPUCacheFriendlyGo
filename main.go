package main

import "fmt"

// Array of structs (inefficient for certain operations)
type Entity struct {
	ID       uint64  // 8 bytes
	X, Y, Z  float64 // 24 bytes
	Velocity float64 // 8 bytes
	Health   int     // 8 bytes
	Type     string  // 16 bytes (pointer + length)
}

type WorldAoS struct {
	Entities []Entity
}

func (w *WorldAoS) UpdatePositions(dt float64) {
	for i := range w.Entities {
		// Loads 64+ bytes but only uses 32 bytes (X, Y, Z, Velocity)
		w.Entities[i].X += w.Entities[i].Velocity * dt
	}
}

// Struct of Arrays
type World struct {
	IDs        []uint64
	Positions  [][3]float64 // xyz together
	Velocities []float64
	Healths    []int
	Types      []string
}

func (w *World) UpdatePositions(dt float64) {
	for i := range w.Positions {
		w.Positions[i][0] += w.Velocities[i] * dt
	}
}

func main() {

	worldAoS := WorldAoS{
		Entities: []Entity{
			{ID: 1, X: 0, Y: 0, Z: 0, Velocity: 0.5, Health: 100, Type: "Player"},
			{ID: 2, X: 1, Y: 1, Z: 1, Velocity: 1.0, Health: 80, Type: "Enemy"},
			{ID: 3, X: 2, Y: 2, Z: 2, Velocity: 1.5, Health: 60, Type: "NPC"},
		},
	}

	fmt.Println("Before update (AoS):", worldAoS.Entities)
	worldAoS.UpdatePositions(2.0)
	fmt.Println("After update (AoS):", worldAoS.Entities)

	// Example usage of World (SoA)
	world := World{
		IDs:        []uint64{1, 2, 3},
		Positions:  [][3]float64{{0, 0, 0}, {1, 1, 1}, {2, 2, 2}},
		Velocities: []float64{0.5, 1.0, 1.5},
		Healths:    []int{100, 80, 60},
		Types:      []string{"Player", "Enemy", "NPC"},
	}

	fmt.Println("Before update:", world.Positions)
	world.UpdatePositions(2.0)
	fmt.Println("After update:", world.Positions)
}
