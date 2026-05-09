package config

type ConfigJson struct {
	DbURL    string `json:"db_url"`
	FeedURL  string `json:"feed_url"`
	Interval string `json:"interval,omitempty"`
}
