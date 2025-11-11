package model

type BuildStatusMessage struct {
	BuildID int32  `json:"buildId"`
	Status  string `json:"status"`
	Logs    string `json:"logs"`
	User    string `json:"user"`
	Tenant  string `json:"tenant"`
}
