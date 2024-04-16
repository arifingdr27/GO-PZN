package gopzn

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

func TestDaily(t *testing.T) {
	currentTime := time.Now()
	fmt.Println("MM-DD-YYYY : ", currentTime.Format("01-02-2006"))
	logger := logrus.New()
	file, _ := os.OpenFile("logrus-"+currentTime.Format("01-02-2006")+".log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})
	logger.SetOutput(file)
	logger.WithFields(logrus.Fields{
		"animal": "walrus",
		"size":   10,
	}).Info("A walrus appears")

	logger.Info("test output")
	logger.Warn("1edVvzU_sOExvlN4lzYWOxF38v5GAJHdbbYUqsderNO0")
}
