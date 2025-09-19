package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/magnaflowlabs/bddrunner/internal/version"
)

func main() {
	var configFile string
	var debugMode bool
	var scenarioFilter string
	var showVersion bool
	flag.StringVar(&configFile, "config", "", "BDD test configuration file (YAML)")
	flag.BoolVar(&debugMode, "debug", false, "Enable debug mode")
	flag.StringVar(&scenarioFilter, "scenarios", "", "Comma-separated list of scenario names to run (e.g., 'scenario1,scenario2')")
	flag.BoolVar(&showVersion, "version", false, "Show version information")
	flag.Parse()

	if showVersion {
		fmt.Println(version.GetVersion())
		os.Exit(0)
	}

	if configFile == "" {
		fmt.Println("Usage: bddrunner -config <config.yaml> [-debug] [-scenarios <scenario1,scenario2>]")
		fmt.Println("Examples:")
		fmt.Println("  bddrunner -config testconfig/kit.yaml")
		fmt.Println("  bddrunner -config testdata/local_test.yaml -debug")
		fmt.Println("  bddrunner -config testdata/mock_test.yaml -scenarios 'test1,test2'")
		os.Exit(1)
	}

	// Create BDD engine
	engine := NewBDDEngine()

	// Set debug mode
	engine.SetDebugMode(debugMode)

	// Set scenario filter
	if scenarioFilter != "" {
		engine.SetScenarioFilter(scenarioFilter)
	}

	// Load configuration file
	if err := engine.LoadConfig(configFile); err != nil {
		fmt.Printf("❌ Configuration Error:\n%v\n\n", err)
		fmt.Println("💡 Tips:")
		fmt.Println("  - Check YAML syntax (indentation, quotes)")
		fmt.Println("  - Verify macro names and parameters")
		fmt.Println("  - Ensure all required steps are defined")
		fmt.Println("  - Check scenario structure (given/when/then)")
		os.Exit(1)
	}

	// Execute tests
	if err := engine.Run(); err != nil {
		log.Fatalf("Test execution failed: %v", err)
	}

	fmt.Println("✅ All tests completed successfully!")
}
