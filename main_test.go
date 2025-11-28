package main

import (
	"testing"
	"time"
)

func BenchmarkWorldAoS_UpdatePositions(b *testing.B) {
	worldAoS := WorldAoS{
		Entities: make([]Entity, 100000),
	}
	for i := range worldAoS.Entities {
		worldAoS.Entities[i] = Entity{
			ID:       uint64(i),
			X:        float64(i),
			Y:        float64(i),
			Z:        float64(i),
			Velocity: float64(i) * 0.1,
			Health:   100,
			Type:     "Entity",
		}
	}

	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		worldAoS.UpdatePositions(0.016) // assuming 60 FPS, dt ~ 16ms
	}
	elapsed := time.Since(start)
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/op")
}

func BenchmarkWorld_UpdatePositions(b *testing.B) {
	world := World{
		IDs:        make([]uint64, 100000),
		Positions:  make([][3]float64, 100000),
		Velocities: make([]float64, 100000),
		Healths:    make([]int, 100000),
		Types:      make([]string, 100000),
	}

	for i := range world.Positions {
		world.IDs[i] = uint64(i)
		world.Positions[i] = [3]float64{float64(i), float64(i), float64(i)}
		world.Velocities[i] = float64(i) * 0.1
		world.Healths[i] = 100
		world.Types[i] = "Entity"
	}

	b.ResetTimer()

	start := time.Now()
	for i := 0; i < b.N; i++ {
		world.UpdatePositions(0.016) // assuming 60 FPS, dt ~ 16ms
	}
	elapsed := time.Since(start)
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/op")
}
