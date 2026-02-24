package zap

type Logger struct{}

func NewProduction() (*Logger, error)            { return &Logger{}, nil }
func (l *Logger) Info(msg string, fields ...any) {}
func (l *Logger) Sugar() *SugaredLogger          { return &SugaredLogger{} }
func (l *Logger) Sync() error                    { return nil }

type SugaredLogger struct{}

func (s *SugaredLogger) Info(args ...any)                   {}
func (s *SugaredLogger) Infof(template string, args ...any) {}
