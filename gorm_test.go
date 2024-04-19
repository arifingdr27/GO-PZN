package gopzn

import (
	"belajar-golang-gorm/models"
	"fmt"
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
	// file, err := os.OpenFile("gorm-"+time.Now().Format("2006-01-02")+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	file, err := os.OpenFile("storage/gorm-"+time.Now().Format("2006-01-02")+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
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

func TestTransaction(t *testing.T) {
	db.Transaction(func(tx *gorm.DB) error {
		// do some database operations in the transaction (use 'tx' from this point, not 'db')
		if err := tx.Create(&models.User{
			ID:       "2",
			Password: "azriel",
			Name: models.Name{
				FirstName:  "azriel",
				MiddleName: "rafiq",
				LastName:   "pradipta",
			},
		}).Error; err != nil {
			// return any error will rollback
			return err
		}

		if err := tx.Create(&models.User{
			ID:       "3",
			Password: "MJ",
			Name: models.Name{
				FirstName:  "khoirunnisa",
				MiddleName: "miftahul",
				LastName:   "jannah",
			},
		}).Error; err != nil {
			return err
		}

		// return nil will commit the whole transaction
		return nil
	})
}

func TestQueryAllObjectIn(t *testing.T) {
	var user = []models.User{}
	err := db.Find(&user, []string{"1", "2", "3"}).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(user))
}

func TestStructCondition(t *testing.T) {
	structCondition := models.User{
		Name: models.Name{
			FirstName: "nur",
		},
	}
	var user models.User
	err := db.Where(structCondition).Find(&user).Error
	assert.Nil(t, err)
	assert.Equal(t, "nur", user.Name.FirstName)
}

func TestMapCondition(t *testing.T) {
	MapCondition := map[string]interface{}{
		"first_name": "azriel",
	}
	var user models.User
	err := db.Where(MapCondition).Find(&user).Error
	assert.Nil(t, err)
	assert.Equal(t, "azriel", user.Name.FirstName)
}

func TestLimitOffset(t *testing.T) {
	var user []models.User
	err := db.Order("id asc").Limit(1).Offset(1).Find(&user).Error
	assert.Nil(t, err)
	assert.Equal(t, 1, len(user))
}

type UserSelectName struct {
	ID         string
	FirstName  string
	MiddleName string
	LastName   string
}

func TestQueryNonModel(t *testing.T) {
	var userSelect = []UserSelectName{}
	err := db.Model(&models.User{}).Select("id", "first_name", "middle_name", "last_name").Find(&userSelect).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(userSelect))
}

func TestUpdate(t *testing.T) {
	user := models.User{}
	err := db.Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)
	fmt.Println(user)
	user.Password = "rahasia"
	err = db.Save(&user).Error
	assert.Nil(t, err)
}

func TestUpdateColumn(t *testing.T) {
	err := db.Model(&models.User{}).Where("id = ?", "1").Updates(
		map[string]interface{}{
			"password": "arifin",
		},
	).Error
	if err != nil {
		panic(err)
	}

	assert.Nil(t, err)
}
