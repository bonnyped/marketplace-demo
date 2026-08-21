package section

type Client struct {
	Catalog ClientCatalog
}

type ClientCatalog struct {
	GrpcAddress string `required:"true" split_words:"true"`
}
