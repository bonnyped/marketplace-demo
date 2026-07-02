package section

type (
	Processor struct {
		// TODO: Добавьте поле WebServer
		WebServer ProcessorWebServer `split_words:"true"`
	}

	ProcessorWebServer struct {
		// TODO: Добавьте поле ListenPort (uint32)
		ListenPort uint32 `default:":8080" split_words:"true"`
	}
)
