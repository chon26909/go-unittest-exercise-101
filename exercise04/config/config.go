package config

type Config struct {
	UserAge              UserAge
	UserRegistationDaily UserRegistationDaily
}

type UserAge struct {
	MinimumAge int
	MaximumAge int
}

type UserRegistationDaily struct {
	AvailableFrom string `mapstructure:"available_from"`
	AvailableTo   string `mapstructure:"available_to"`
}
