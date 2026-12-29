package server

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/spf13/viper"
)

// Config Central access point to all config properties.
// The basic principle is that we want to fail on startup if a config property is missing.
type Config struct {
	p map[string]string
}

// Get returns a cached property value.
func (c *Config) Get(property string) string {
	val := c.p[property]
	if val == "" && viper.IsSet(property) {
		c.p[property] = viper.GetString(property)
		val = c.p[property]
	}
	return val
}

// GetInt fetches the property as string and attempts at parsing it as int
func (c *Config) GetInt(property string) int {
	sInt := c.Get(property)
	if sInt == "" {
		return 0
	}
	i, err := strconv.Atoi(sInt)
	if err != nil {
		panic(fmt.Sprintf("Error while parsing value of property: %s. Stringvalue: %s, Error: %s", property, sInt, err))
	}
	return i
}

// GetDuration fetches the property as string and attempts at parsing it as duration string
func (c *Config) GetDuration(property string) (time.Duration, error) {
	sDur := c.Get(property)
	if sDur == "" {
		return time.Duration(0), nil
	}
	dur, err := time.ParseDuration(sDur)
	if err != nil {
		return 0, fmt.Errorf("Error while parsing value of property: %s. Stringvalue: %s, Error: %w", property, sDur, err)
	}
	return dur, nil
}

// CreateConfig creates a new Config object and initializes it from the given
// config file and/or environment variables. The config file is optional; a
// missing file is ignored. An existing but unreadable or invalid file still
// fails startup. Environment variables override file values. Env names follow
// Viper's default mapping: the property key uppercased as-is (readTimeout ->
// READTIMEOUT).
//
// To follow the principle described for Config, required keys are loaded here.
// If another key is requested later on then the application will fail. So
// properties should contain every key that will ever be needed.
func CreateConfig(path string, name string, properties []string) Config {
	var config Config = Config{
		p: make(map[string]string),
	}

	dir, _ := os.Getwd()
	log.Printf("Initializing config.. at path: %s", dir)

	viper.SetConfigName(name)         // name of config file (without extension)
	viper.AddConfigPath(path)         // path to look for the config file during normal exec
	viper.AddConfigPath("../" + path) // path to look for the config file during package test
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Printf("Config file %q not found; using environment variables", name)
		} else {
			// Config file was found but another error was produced
			log.Fatal("Error while reading config file")
		}
	} else {
		log.Println("...done!")
	}

	config.LoadProperties(properties)
	return config
}

// SetProperty Allows to programmatically add properties or change their value if the key already exists.
// Only strings are supported for storage. But they can be converted with the appropriate Get methods.
func (c *Config) SetProperty(key string, value string) {
	c.p[key] = value
}

// LoadProperties attempts to load all provided properties from the config file
// or environment into memory. Environment variables override file values.
func (c *Config) LoadProperties(properites []string) {
	for _, prop := range properites {
		if !viper.IsSet(prop) {
			log.Panicf("Following property was requested as mandatory but was not found in the config file or environment: %s", prop)
		}
		val := viper.GetString(prop)
		c.SetProperty(prop, val)
	}
}
