package models

type GameBeacon struct {
	ID    uint32
	Slot  int
	Order int
	Layer uint8
	X, Y  float64
}

type GameBeacons struct {
	Used, Limit int
	// Items follow the order in which the game created the beacons.
	Items []GameBeacon
}
