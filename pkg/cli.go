package service

import (
	"errors"
	"flag"
)

var (
	MediaConfigRequiredErr = errors.New("media config file is required")
)

type CLIOptions struct {
	MediaConfig string
}

type CLIParser struct {
}

func NewCLIParser() *CLIParser {
	return &CLIParser{}
}

func (c *CLIParser) Parse() (*CLIOptions, error) {
	opts := parseFlags()
	err := validateOptions(opts)
	return opts, err
}

func parseFlags() *CLIOptions {
	var opts CLIOptions
	flag.StringVar(&opts.MediaConfig, "media-configuration-file", "", "media.yaml")
	flag.Parse()
	return &opts
}

func validateOptions(
	opts *CLIOptions,
) error {
	if opts.MediaConfig == "" {
		return MediaConfigRequiredErr
	}
	return nil
}
