package flags

import (
	"flag"
	"fmt"
	"os"
)

type Flags struct {
	ConfigPath    string
	PurchasesPath string
}

func Load(defaultConfigPath string) (*Flags, error) {

	var configPath string
	var pathToPurchasesFile string

	flag.StringVar(&configPath, "config_path", defaultConfigPath, "path to config file")
	flag.StringVar(&configPath, "c", defaultConfigPath, "path to config file (shorthand)")

	flag.StringVar(&pathToPurchasesFile, "purchases_path", "", "path to purchases file")
	flag.StringVar(&pathToPurchasesFile, "p", "", "path to purchases file (shorthand)")

	flag.Parse()

	if pathToPurchasesFile == "" {
		return nil, fmt.Errorf("purchases file path is required")
	}

	stat, err := os.Stat(pathToPurchasesFile)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("purchases file does not exist: %s", pathToPurchasesFile)
		}
		return nil, fmt.Errorf("error occurred while checking purchases file: %s", pathToPurchasesFile)
	}

	if stat.IsDir() {
		return nil, fmt.Errorf("purchases file path is a directory: %s", pathToPurchasesFile)
	}

	stat, err = os.Stat(configPath)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file does not exist: %s", configPath)
		}
		return nil, fmt.Errorf("error occurred while checking config file: %s", configPath)
	}

	if stat.IsDir() {
		return nil, fmt.Errorf("config file path is a directory: %s", configPath)
	}

	return &Flags{
		ConfigPath:    configPath,
		PurchasesPath: pathToPurchasesFile,
	}, nil
}
