package config

import "os"

// DemoMode reports whether DEMO_MODE=true: no price, rate or dividend provider
// is called, and calculations use the prices already in the database.
func DemoMode() bool { return os.Getenv("DEMO_MODE") == "true" }
