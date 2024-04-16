package gopzn

import (
	"fmt"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLogger(t *testing.T) {
	logrus := logrus.New()

	logrus.Println("hallo test")
	fmt.Println("wkwkwk test")
}
