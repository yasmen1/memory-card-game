package main

type Stats struct {
	Attempts       int
	PairsFound     int
	PairsRemaining int
	Score          int
}

func UpdateStats(stats *Stats, matched bool) {
	stats.Attempts++

	if matched {
		stats.PairsFound++
		stats.PairsRemaining--
		stats.Score += 10
	}
}
func NewStats(totalPairs int) Stats {

	return Stats{
		Attempts:       0,
		PairsFound:     0,
		PairsRemaining: totalPairs,
		Score:          0,
	}

}
