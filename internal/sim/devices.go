package sim

const (
	MagnetTripCurrent = 132.0
	ChuteTripLevel    = 150.0
)

func (d Devices) MagnetTrip() bool {
	return d.Current > MagnetTripCurrent
}

func (d Devices) ChuteTrip() bool {
	return d.ChuteLevel > ChuteTripLevel
}
