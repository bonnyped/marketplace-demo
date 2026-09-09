package main

import (
	"fmt"
	"os"

	"github.com/bonnyped/order-service/cmd"
	"github.com/bonnyped/order-service/internal/app/constant"
	msentry "github.com/bonnyped/order-service/internal/app/monitor/sentry"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    constant.AppName,
		Version: constant.Version,
		Usage:   "Order management service",
		Commands: []*cli.Command{
			cmd.WebServer(),
			cmd.SubDeliveryCalculated(),
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "no-json",
				Usage: "Human-readable log format",
			},
		},
	}
	defer msentry.Flush()

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
