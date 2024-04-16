package gopzn

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLevel(t *testing.T) {
	logging := logrus.New()
	logging.SetLevel(logrus.TraceLevel)
	logging.Trace("hai Trace")
	logging.Debug("hai Debug")
	logging.Info("hai Info")
	// logging.Fatal("hai Fatal")
	// logging.Panic("hai Panic")
}
