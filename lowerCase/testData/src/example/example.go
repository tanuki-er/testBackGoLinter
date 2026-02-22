package example

// --- фиктивный логгер для тестов ---
type Logger struct{}

var log = Logger{}

func (l Logger) Info(msg string)  {}
func (l Logger) Error(msg string) {}
func (l Logger) Warn(msg string)  {}
func (l Logger) Debug(msg string) {}

// --- тестовые вызовы ---
func main() {
	log.Info("Starting server!") // want "log message should start with lowercase letter"
	log.Info(`server started!`)  // want "log message must not contain special symbols or emojis"
	log.Info("server\nstarted")  // want "log message must not contain special symbols or emojis"
	log.Info("server started")   // OK
	log.Info("starting server")  // OK
}
