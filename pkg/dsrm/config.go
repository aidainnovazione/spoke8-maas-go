package dsrm

type DSRMConfig struct {
	Enable             bool      `toml:"enable" yaml:"enable"`
	Url                string    `toml:"url" yaml:"url"`
	AuthUrl            string    `toml:"authUrl" yaml:"authUrl"`
	ClientId           string    `toml:"clientid" yaml:"clientid"`
	ClientSecret       string    `toml:"clientSecret" yaml:"clientSecret"`
	Paths              DSRMPaths `toml:"paths" yaml:"paths"`
	NapVersion         string    `toml:"napVersion" yaml:"napVersion"`
	ThresholdSignaling string    `toml:"thresholdSignaling" yaml:"thresholdSignaling"`
	TravelerId         string    `toml:"travelerId" yaml:"travelerId"`
	TravelerType       string    `toml:"travelerType" yaml:"travelerType"`
	ServiceCost        string    `toml:"serviceCost" yaml:"serviceCost"`
	Fare               string    `toml:"fare" yaml:"fare"`
	FareType           string    `toml:"fareType" yaml:"fareType"`
	PaymentType        string    `toml:"paymentType" yaml:"paymentType"`
	SourceReplanning   string    `toml:"sourceReplanning" yaml:"sourceReplanning"`
	ReasonReplanning   string    `toml:"reasonReplanning" yaml:"reasonReplanning"`
}

type DSRMPaths struct {
	RegisterTrip string `toml:"registerTrip" yaml:"registerTrip"`
	UpdateTrip   string `toml:"updateTrip" yaml:"updateTrip"`
	EndTrip      string `toml:"endTrip" yaml:"endTrip"`
}
