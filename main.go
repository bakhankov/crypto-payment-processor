package main

import (
	"crypto-payment-processor/app"
	"os"

	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()

	application, err := app.NewApp(logger)
	if err != nil {
		logger.Errorf("Error initializing application: %v", err)
		os.Exit(1)
	}

	err = application.Run()
	if err != nil {
		logger.Errorf("Error running application: %v", err)
		os.Exit(1)
	}
}
