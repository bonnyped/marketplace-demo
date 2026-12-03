package cmd

import (
	"strings"

	"github.com/bonnyped/order-service/internal/app/builder"
	"github.com/urfave/cli/v2"
)

func SubDeliveryCalculated() *cli.Command {
	return &cli.Command{
		Name:    "subscribe-delivery-calculated",
		Aliases: []string{"sdc"},
		Usage:   "Start service that handles messages from Kafka topic order.delivery.calculated",
		Description: strings.TrimSpace(`
Initializes all dependencies (config, DB, repositories, services, handlers). Graceful shutdown on SIGINT/SIGTERM.
`),
		Action:          cmdSubDeliveryCalculated,
		HideHelpCommand: true,
	}
}

func cmdSubDeliveryCalculated(cCtx *cli.Context) error {
	b := builder.NewBuilder(cCtx)
	b.BuildConfig()
	b.BuildMonitorOpenTelemetry()
	b.BuildRepoConnPostgres()
	b.BuildRepoOrder()
	b.BuildBrokerKafka()
	b.BuildBusDeliveryCalculated()
	b.BuildServiceOrderConsumer()
	b.BuildProcOrderCalculate()
	b.Run()

	return nil
}
