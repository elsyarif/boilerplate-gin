// #nosec

//nolint:govet,gosimple,errcheck,unused,ineffassign,staticcheck
package logger

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/elsyarif/boilerplate-gin/pkg/config"
	"github.com/sirupsen/logrus"
)

const (
	Foldering = "foldering/what/what"
)

var (
	ServiceName = "SERVICENAME"
	LvlError    = "error"
	LvlInfo     = "info"
	LvlWarn     = "warning"
)

type Fields map[string]interface{}

type Logger interface {
	InitLogger()
	Info(msg string, fields Fields, path string)
	Error(msg string, fields Fields, path string)
	Warn(msg string, fields Fields, path string)
	Debug(msg string, fields Fields, path string)
	Fatal(msg string, fields Fields, path string)
	Panic(msg string, fields Fields, path string)
}

type Log struct {
	Event        string
	StatusCode   interface{}
	ResponseTime time.Duration
	Method       string
	Response     interface{} `json:"response"`
	Key          string      `json:"key,omitempty"`
	Request      interface{} `json:"request"`
	URL          string      `json:"url"`
	Message      interface{} `json:"message"`
	Query        string      `json:"query"`
	ClientIP     string      `json:"client_ip"`
	UserAgent    string      `json:"user_agent"`
	SupportID    string      `json:"support_id"`
	Monitor      string      `json:"monitor"`
	CoOrderId    string      `json:"co_order_id"`
}

type apiLogger struct {
	cfg    *config.Config
	logrus *logrus.Logger
}

// NewLogger App Logger constructor
func NewLogger(cfg *config.Config) *apiLogger {
	return &apiLogger{
		cfg: cfg,
	}
}

func (l *apiLogger) InitLogger() {
	l.logrus = logrus.New()

	if l.cfg.Logs.Format == "text" {
		l.logrus.SetFormatter(&logrus.TextFormatter{
			ForceQuote:      false,
			TimestampFormat: "2006-01-02 15:04:05",
			DisableQuote:    true,
		})
	} else if l.cfg.Logs.Format == "json" {
		l.logrus.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat:   "2006-01-02 15:04:05",
			PrettyPrint:       false,
			DisableHTMLEscape: true,
		})
	}

	level, err := logrus.ParseLevel(l.cfg.Logs.Level)
	if err != nil {
		level = logrus.DebugLevel
	}
	l.logrus.SetLevel(level)
}

func (l *apiLogger) writeFile(path string) {
	logName := fmt.Sprintf("%s/%s.log", path, l.cfg.Logs.Name)
	useAWSConfig, _ := strconv.ParseBool(os.Getenv("USE_AWS_CONFIG"))
	if !useAWSConfig {
		l.checkDir(logName)
		// #nosec
		file, err := os.OpenFile(logName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0755)
		if err == nil {
			l.logrus.Out = file
			l.logRotate(logName, path, file)
		} else {
			l.logrus.Info("Failed to log to file, using default stderr")
			log.Println("err OpenFile", err)
		}

	} else {
		l.logrus.Out = os.Stdout
	}
}

// checkDir ensures the directory for the log file exists.
// If it doesn't, the directory gets created.
func (l *apiLogger) checkDir(logName string) {
	dir := filepath.Dir(logName)
	if _, err := os.Stat(logName); os.IsNotExist(err) {
		er := os.MkdirAll(dir, 0755)
		if er != nil {
			log.Fatalf("Failed to create directory: %v", err)
		}
	}
}

// logRotate handles log rotation based on the date. It closes the current log file and renames it with the date,
// then creates a new log file. If an error occurs during file operations, the method logs the error and defaults to stderr.
func (l *apiLogger) logRotate(logName, path string, file *os.File) {
	fileInfo, err := os.Stat(logName)
	if err != nil {
		log.Println("err get file info", err)
	}

	fileTime := fileInfo.ModTime()
	currentTime := time.Now()

	if fileTime.Day() != currentTime.Day() {
		_ = file.Close()

		newFilename := l.cfg.Logs.Name + "_" + fileTime.Format("2006-01-02") + ".log"

		if err = os.Rename(logName, fmt.Sprintf("%s/%s", path, newFilename)); err != nil {
			log.Println("err rename file", err)
		}

		// #nosec
		file, err := os.OpenFile(logName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0755)
		if err == nil {
			l.logrus.Out = file
		} else {
			log.Println("err", err)
			l.logrus.Info("Failed to log to file, using default stderr")
		}
	}
}

// Info logs an informational message with the provided fields and log path.
// If no path is provided, the default path from the configuration is used.  A relative
// `path` may be provided to create subdirectories within the default log directory.
func (l *apiLogger) Info(message string, fields Fields, path string) {
	logPath := l.cfg.Logs.Path
	fmt.Println("logPath", logPath)
	if path != "" {
		logPath = filepath.Join(logPath, path) // join log path `logs/` destination from path
	}

	l.cfg.Logs.Name = "info"

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 200
	}

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Info(message)
}

func (l *apiLogger) Error(message string, fields Fields, path string) {
	_, filePath, line, _ := runtime.Caller(1)
	projectDir, _ := filepath.Abs(".")
	relativePath := strings.TrimPrefix(filePath, projectDir+"/")

	fields["file"] = fmt.Sprintf("%s:%d", relativePath, line)

	logPath := l.cfg.Logs.Path
	if path != "" {
		logPath = filepath.Join(logPath, path)
	}

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 500
	}

	l.cfg.Logs.Name = "error"

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Error(message)
}

func (l *apiLogger) Warn(message string, fields Fields, path string) {
	logPath := l.cfg.Logs.Path
	if path != "" {
		logPath = filepath.Join(logPath, path)
	}

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 400
	}

	l.cfg.Logs.Name = "warning"

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Warn(message)
}

func (l *apiLogger) Debug(message string, fields Fields, path string) {
	logPath := l.cfg.Logs.Path
	if path != "" {
		logPath = filepath.Join(logPath, path)
	}

	l.cfg.Logs.Name = "debug"

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 100
	}

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Debug(message)
}

func (l *apiLogger) Fatal(message string, fields Fields, path string) {
	_, filePath, line, _ := runtime.Caller(1)
	projectDir, _ := filepath.Abs(".")
	relativePath := strings.TrimPrefix(filePath, projectDir+"/")

	fields["file"] = fmt.Sprintf("%s:%d", relativePath, line)

	logPath := l.cfg.Logs.Path
	if path != "" {
		logPath = filepath.Join(logPath, path)
	}

	l.cfg.Logs.Name = "fatal"

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 500
	}

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Fatal(message)
}

func (l *apiLogger) Panic(message string, fields Fields, path string) {
	fields["file"] = getPanicLine(debug.Stack())

	logPath := l.cfg.Logs.Path
	if path != "" {
		logPath = filepath.Join(logPath, path)
	}

	l.cfg.Logs.Name = "panic"

	// find key status_code if "" replace
	if value, ok := fields["status_code"]; ok && value == nil {
		fields["status_code"] = 503
	}

	l.writeFile(logPath)
	l.logrus.WithFields(logrus.Fields(fields)).Error(message)
}

func (l *Log) Fields() Fields {
	if l.Response == nil {
		l.Response = "EMPTY"
	}

	if l.Request == nil {
		l.Request = "EMPTY"
	}

	fields := logrus.Fields{
		"event":         l.Event,        //dinamic value
		"key":           l.Key,          //dinamic value
		"status_code":   l.StatusCode,   //dinamic value
		"response_time": l.ResponseTime, //dinamic value
		"method":        l.Method,
		"request":       l.Request,
		"response":      l.Response,
		"url":           l.URL,
		"client-ip":     l.ClientIP,
		"user-agent":    l.UserAgent,
		"query":         l.Query,
		"message":       l.Message,
		"monitor":       l.Monitor,
		"support_id":    l.SupportID,
		"co_order_id":   l.CoOrderId,
	}

	return Fields(fields)
}

// SetEvent ServiceName + event
func (l *Log) SetEvent(event string) {
	l.Event = fmt.Sprintf("%s-%s", ServiceName, event)
}

func (l *Log) SetResponseTime(t time.Duration) {
	l.ResponseTime = t
}

// SetStatusCode set staus code from response
func (l *Log) SetStatusCode(code int) {
	l.StatusCode = code
}

func (l *Log) SetResponse(response interface{}) {
	l.Response = response
}

func (l *Log) SetRequest(request interface{}) {
	l.Request = request
}

func (l *Log) SetKey(key string) {
	l.Key = key
}

func (l *Log) SetMessage(message string) {
	l.Message = message
}

// SetSupportID from context then make sure key is `support_id`
func (l *Log) SetSupportID(ctx context.Context) {
	if supportID, ok := ctx.Value("support_id").(string); ok {
		l.SupportID = fmt.Sprintf("%s", supportID)
	}
}

// SetCoOrderId from context then make sure key is `co_order_id`
func (l *Log) SetCoOrderId(ctx context.Context) {
	if coOrderId, ok := ctx.Value("co_order_id").(string); ok {
		l.CoOrderId = fmt.Sprintf("%s", coOrderId)
	}
}

// SetURL from context then make sure key is `url`
func (l *Log) SetURL(ctx context.Context) {
	if url, ok := ctx.Value("fullpath").(string); ok {
		l.URL = fmt.Sprintf("%s", url)
	}
}

func getPanicLine(stack []byte) string {
	lines := bytes.Split(stack, []byte("\n"))
	// Skip the first line as it contains stack() info
	if len(lines) > 1 {

		panicLine := ``
		for line := range lines {
			if line > 10 && line < 20 {
				panicLine += string(lines[line])
				panicLine += "\t"
			}
		}

		return panicLine

	}
	return "" // or handle the case where no panic line is found
}
