package main

import (
	"encoding/json"
	"io"
	"os"
	"time"

	"apk-source-sink/internal/cli"
)

var (
	buildVersion         = "0.0.0-dev"
	buildToolchainSHA256 = "sha256:unknown"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now))
}

func run(arguments []string, stdout, stderr io.Writer, now func() time.Time) int {
	scanArguments, err := cli.ParseScanArguments(arguments)
	if err != nil {
		_ = cli.WriteRejection(stderr, cli.InvalidRequestReason)
		return cli.RequestRejectedExit
	}
	request, err := cli.NewScanRequest(scanArguments, now())
	if err != nil {
		_ = cli.WriteRejection(stderr, cli.InvalidRequestReason)
		return cli.RequestRejectedExit
	}
	if err := json.NewEncoder(stdout).Encode(request); err != nil {
		_ = cli.WriteRejection(stderr, "INTERNAL_EVENT_INVALID")
		return cli.RequestRejectedExit
	}
	return 0
}
