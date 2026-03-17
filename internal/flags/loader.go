package flags

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Flags struct {
	ConfigPath    string
	InputPath     string
	PurchasesPath string
	FileName      string
}

func Load(defaultConfigPath string) (*Flags, error) {

	var (
		configPath                  string
		purchasesFileSaveFolderPath string
		fileName                    string
		inputPath                   string
	)

	flag.StringVar(&configPath, "config_path", defaultConfigPath, "path to config file")
	flag.StringVar(&configPath, "c", defaultConfigPath, "path to config file (shorthand)")

	flag.StringVar(&purchasesFileSaveFolderPath, "purchases_path", "", "path to purchases file - required")
	flag.StringVar(&purchasesFileSaveFolderPath, "p", "", "path to purchases file (shorthand) - required")

	flag.StringVar(&fileName, "name", "", "name of the purchase report - required")
	flag.StringVar(&fileName, "n", "", "name of the purchase report (shorthand) - required")

	flag.StringVar(&inputPath, "input_path", "", "path to input file - required")
	flag.StringVar(&inputPath, "i", "", "path to input file (shorthand) - required")

	flag.Parse()

	if purchasesFileSaveFolderPath == "" {
		return nil, fmt.Errorf("purchases file path is required")
	}

	stat, err := os.Stat(purchasesFileSaveFolderPath)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("purchases file save path does not exist: %s", purchasesFileSaveFolderPath)
		}
		return nil, fmt.Errorf("error occurred while checking purchases file save path: %s", purchasesFileSaveFolderPath)
	}

	if !stat.IsDir() {
		return nil, fmt.Errorf("purchases file save path should be a directory: %s", purchasesFileSaveFolderPath)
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

	if inputPath == "" {
		return nil, fmt.Errorf("input file path is required")
	}
	stat, err = os.Stat(inputPath)

	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("input file does not exist: %s", inputPath)
		}
		return nil, fmt.Errorf("error occurred while checking input file: %s", inputPath)
	}

	if stat.IsDir() {
		return nil, fmt.Errorf("input file path is a directory: %s", inputPath)
	}

	if fileName == "" {
		return nil, fmt.Errorf("report name is required")
	}

	ext := filepath.Ext(fileName)

	cleanFileName := strings.TrimSuffix(fileName, ext)

	return &Flags{
		ConfigPath:    configPath,
		PurchasesPath: purchasesFileSaveFolderPath,
		FileName:      cleanFileName,
		InputPath:     inputPath,
	}, nil
}
