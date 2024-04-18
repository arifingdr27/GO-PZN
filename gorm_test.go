package gopzn

import (
	"belajar-golang-gorm/models"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func OpenConnection() *gorm.DB {
	dsn := "root:password@tcp(localhost:3306)/belajar_golang_gorm?charset=utf8mb4&parseTime=True&loc=Local"
	// file, err := os.Create("gorm-" + time.Now().Format("2006-01-02") + ".log")
	file, err := os.OpenFile("gorm-"+time.Now().Format("2006-01-02")+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	fileLogger := logger.New(
		log.New(io.MultiWriter(os.Stdout, file), "\r\n", log.LstdFlags),
		// log.Default()
		logger.Config{
			LogLevel: logger.Info,
		},
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info),
		Logger: fileLogger,
	})

	if err != nil {
		panic(err)
	}

	return db
}

var db = OpenConnection()

func TestOpenConnection(t *testing.T) {
	assert.NotNil(t, db)
}

func TestExecuteSql(t *testing.T) {
	err := db.Exec("insert into sample(id,name) values(?,?)", "1", "arifin").Error
	assert.Nil(t, err)
	err = db.Exec("insert into sample(id,name) values(?,?)", "2", "khoirunnisaMJ").Error
	assert.Nil(t, err)
	err = db.Exec("insert into sample(id,name) values(?,?)", "3", "azriel").Error
	assert.Nil(t, err)
}
func TestRawSql(t *testing.T) {
	var sample models.Sample
	err := db.Raw("SELECT id,name from sample where id = ?", "1").Scan(&sample).Error
	assert.Nil(t, err)
	assert.Equal(t, "arifin", sample.Name)

	err = db.Take(&sample).Error
	assert.Nil(t, err)
	assert.Equal(t, "arifin", sample.Name)

	var samples []models.Sample
	err = db.Raw("SELECT id,name from sample").Scan(&samples).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(samples))

	err = db.Find(&samples).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(samples))
}

func TestCreateSql(t *testing.T) {
	var user = models.User{
		ID:       "1",
		Password: "arifin",
		Name: models.Name{
			FirstName:  "nur",
			MiddleName: "arifin",
		},
	}
	result := db.Create(&user)
	assert.Nil(t, result.Error)
	assert.Equal(t, int64(1), result.RowsAffected)
}
