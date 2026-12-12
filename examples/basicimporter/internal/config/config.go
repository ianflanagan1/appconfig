// Package config contains the basicimporter application's configuration.
package config

import (
	"errors"
	"strings"

	"github.com/ianflanagan1/tomlconfig"
)

// Config is the basicimporter application's whole configuration.
type Config struct {
	Server Server
	Log    Log
}

// Server says where the application listens.
type Server struct {
	Host Host
	Port Port
}

// Log says how the application logs.
type Log struct {
	Level LogLevel
}

// Host is a non-blank host name or address.
type Host string

// Port is a TCP port, from 1 to 65535.
type Port int

// LogLevel is the least severe level of message that is logged.
type LogLevel string

// The log levels a config file may name.
const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// Parse is the application's tomlconfig.ParseFunc: it reads the [server] and
// [log] tables and checks each value.
func Parse(data tomlconfig.Data) (Config, error) {
	// Get each table
	serverData, err := data.Table("server")
	if err != nil {
		return Config{}, err
	}

	logData, err := data.Table("log")
	if err != nil {
		return Config{}, err
	}

	// Parse each table
	server, err := parseServer(serverData)
	if err != nil {
		return Config{}, err
	}

	log, err := parseLog(logData)
	if err != nil {
		return Config{}, err
	}

	// Build and return
	return Config{Server: server, Log: log}, nil
}

func parseServer(data tomlconfig.Data) (Server, error) {
	host, err := tomlconfig.ParseKey(data, "host", tomlconfig.Data.String, parseHost)
	if err != nil {
		return Server{}, err
	}

	port, err := tomlconfig.ParseKey(data, "port", tomlconfig.Data.Int, parsePort)
	if err != nil {
		return Server{}, err
	}

	return Server{Host: host, Port: port}, nil
}

func parseLog(data tomlconfig.Data) (Log, error) {
	level, err := tomlconfig.ParseKey(data, "level", tomlconfig.Data.String, parseLogLevel)
	if err != nil {
		return Log{}, err
	}

	return Log{Level: level}, nil
}

func parseHost(value string) (Host, error) {
	if strings.TrimSpace(value) == "" {
		return "", errors.New("must not be blank")
	}

	return Host(value), nil
}

func parsePort(value int) (Port, error) {
	if value < 1 || value > 65535 {
		return 0, errors.New("must be between 1 and 65535")
	}

	return Port(value), nil
}

func parseLogLevel(value string) (LogLevel, error) {
	switch value {
	case string(LogLevelDebug), string(LogLevelInfo), string(LogLevelWarn), string(LogLevelError):
		return LogLevel(value), nil
	default:
		return "", errors.New("must be one of debug, info, warn, error")
	}
}
