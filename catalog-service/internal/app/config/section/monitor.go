package section

type Monitor struct {
	// TODO: Добавьте поля LogLevel и Environment
	LogLevel    string `default:"debug" split_words:"true"`
	Environment string `default:"development"`
}
