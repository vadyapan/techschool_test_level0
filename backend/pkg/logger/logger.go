package logger

import "github.com/sirupsen/logrus"

const (
	colorReset  = "\033[0m"
	colorSky    = "\033[36m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
)

type ColorFormatter struct {
	logrus.TextFormatter
}

func (f *ColorFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	data, err := f.TextFormatter.Format(entry)
	if err != nil {
		return nil, err
	}

	switch entry.Level {
	case logrus.InfoLevel:
		data = []byte(colorSky + string(data) + colorReset)
	case logrus.WarnLevel:
		data = []byte(colorYellow + string(data) + colorReset)
	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		data = []byte(colorRed + string(data) + colorReset)
	}

	return data, nil
}

func Init() {
	logrus.SetFormatter(&ColorFormatter{
		TextFormatter: logrus.TextFormatter{
			FullTimestamp: true,
		},
	})
}
