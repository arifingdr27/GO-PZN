package gopzn

import (
	"belajar-golang-gorm/models"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}

	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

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

func TestAutoIncrement(t *testing.T) {
	for i := 0; i < 10; i++ {
		userLog := models.UserLog{
			UserId: "1",
			Action: "Testing Log",
		}
		result := db.Create(&userLog)
		assert.Nil(t, result.Error)
	}
}
func ParseMilliTimestamp(tm int64) time.Time {
	sec := tm / 1000
	msec := tm % 1000
	return time.Unix(sec, msec*int64(time.Millisecond))
}

func UnixMilli(tm int64) time.Time {
	t := time.UnixMilli(tm).Local()
	return t
}

func TestConvertMilliToDateTime(t *testing.T) {
	var user = models.UserLog{}
	err := db.Model(&models.UserLog{}).Find(&user).Error
	assert.Nil(t, err)
	fmt.Println(user)
	date := ParseMilliTimestamp(int64(user.CreatedAt))
	fmt.Println("date")
	fmt.Println(date)

	r := UnixMilli(int64(user.CreatedAt))
	fmt.Println("rawd")
	fmt.Println(r)

}

func TestDelete(t *testing.T) {
	var user models.User
	err := db.Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)

	err = db.Delete(&user).Error
	assert.Nil(t, err)

	err = db.Delete(&models.User{}, "id = ?", "2").Error
	assert.Nil(t, err)

	err = db.Where("id = ?", "3").Delete(&models.User{}).Error
	assert.Nil(t, err)
}

func TestSoftDelete(t *testing.T) {
	// todo := models.Todo{
	// 	UserId:      "1",
	// 	Title:       "ayam",
	// 	Description: "ayam",
	// }
	// result := db.Create(&todo)
	// assert.Nil(t, result.Error)
	// delete := db.Where("User_id = ?", "1").Delete(&models.Todo{})
	// assert.Nil(t, delete.Error)
	getTodo := models.Todo{}
	db.First(&getTodo, "User_id = ?", "1")
	fmt.Println(getTodo.Title)

}

func TestBookGormModel(t *testing.T) {
	book := models.Book{
		Name: "tersier",
	}
	err := db.Create(&book).Error
	assert.Nil(t, err)
}

func TestCreate(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		user := models.User{
			ID:       "1",
			Password: "rahasia",
			Name: models.Name{
				FirstName: "azriel",
			},
			Information: "apa aja",
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		wallet := models.Wallet{
			UserId:  "1",
			Balance: 100000,
		}
		if err := tx.Create(&wallet).Error; err != nil {
			return err
		}

		return nil
	})
	assert.Nil(t, err)
}

func TestPreloadQuery(t *testing.T) {
	user := models.User{}
	err := db.Model(&user).Preload("Wallet").Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, uint(1), user.Wallet.ModelWithoutDeletedat.ID)
}

func TestJoinQuery(t *testing.T) {
	user := models.User{}
	err := db.Model(&user).Joins("Wallet").Take(&user, "users.id = ?", "1").Error
	assert.Nil(t, err)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, uint(1), user.Wallet.ModelWithoutDeletedat.ID)
}

func TestAutoCreateUpdate(t *testing.T) {
	user := models.User{
		ID:       "2",
		Password: "rahasia",
		Name: models.Name{
			FirstName: "User 20",
		},
		Wallet: models.Wallet{
			UserId:  "2",
			Balance: 50000,
		},
	}

	err := db.Create(&user).Error
	assert.Nil(t, err)
}

func TestSkipAutoCreateUpdate(t *testing.T) {
	user := models.User{
		ID:       "21",
		Password: "rahasia",
		Name: models.Name{
			FirstName: "User 21",
		},
		Wallet: models.Wallet{
			UserId:  "21",
			Balance: 1000000,
		},
	}

	err := db.Omit(clause.Associations).Create(&user).Error
	assert.Nil(t, err)
}

func TestUserAndAddresses(t *testing.T) {
	user := models.User{
		ID:       "2",
		Password: "rahasia123",
		Name: models.Name{
			FirstName: "User 50",
		},
		Wallet: models.Wallet{
			UserId:  "2",
			Balance: 50000,
		},
		Addresses: []models.Address{
			{
				UserId:  "2",
				Address: "Jalan A",
			},
			{
				UserId:  "2",
				Address: "Jalan B",
			},
		},
	}

	err := db.Save(&user).Error
	assert.Nil(t, err)
}

func TestPreloadJoinOneToMany(t *testing.T) {
	var users []models.User
	err := db.Model(&models.User{}).Preload("Addresses").Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
}

func TestTakePreloadJoinOneToMany(t *testing.T) {
	var user models.User
	err := db.Model(&models.User{}).Preload("Addresses").Joins("Wallet").
		Take(&user, "users.id = ?", "2").Error
	assert.Nil(t, err)
}

func TestBelongsTo(t *testing.T) {
	fmt.Println("preload")
	var address []models.Address
	err := db.Model(&models.Address{}).Preload("User").Find(&address).Error
	assert.Nil(t, err)

	fmt.Println("joins")
	var address2 []models.Address
	err = db.Model(&models.Address{}).Joins("User").Find(&address2).Error
	assert.Nil(t, err)
}

func TestBelongsToWallet(t *testing.T) {
	fmt.Println("preload")
	var wallet []models.Wallet
	err := db.Model(&models.Wallet{}).Preload("User").Find(&wallet).Error
	assert.Nil(t, err)

	fmt.Println("joins")
	var wallet2 []models.Wallet
	err = db.Model(&models.Wallet{}).Joins("User").Find(&wallet2).Error
	assert.Nil(t, err)
	assert.Equal(t, 5, len(wallet2))
	// fmt.Printf("%+v\n", wallet2)
}
func TestCreateManyToMany(t *testing.T) {
	product := models.Product{
		ID:    "P001",
		Name:  "Contoh Product",
		Price: 1000000,
	}
	err := db.Create(&product).Error
	assert.Nil(t, err)

	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "1",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)

	err = db.Table("user_like_product").Create(map[string]interface{}{
		"user_id":    "2",
		"product_id": "P001",
	}).Error
	assert.Nil(t, err)
}

func TestPreloadManyToMany(t *testing.T) {
	var product []models.Product
	err := db.Model(&models.Product{}).Preload("LikedByUsers").Find(&product).Error
	assert.Nil(t, err)
	b, _ := json.Marshal(product)
	fmt.Println(string(b))
}

func TestPreloadManyToManyProductBytake(t *testing.T) {
	var product []models.Product
	err := db.Model(&models.Product{}).Preload("LikedByUsers").Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)
	b, _ := json.Marshal(product)
	fmt.Println(string(b))
}

func TestPreloadManyToManyUser(t *testing.T) {
	var user []models.User
	err := db.Preload("Product").Find(&user).Error
	assert.Nil(t, err)
	b, _ := json.Marshal(user)
	fmt.Println(string(b))
}
func TestPreloadManyToManyUserByTake(t *testing.T) {
	var user []models.User
	err := db.Preload("Product").Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)
	b, _ := json.Marshal(user)
	fmt.Println(string(b))
}

func TestAssociationFind(t *testing.T) {
	var product models.Product
	err := db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	var users []models.User
	err = db.Model(&product).Association("LikedByUsers").Find(&users)
	assert.Nil(t, err)
	b, _ := json.Marshal(users)
	fmt.Println(string(b))
	// assert.Equal(t, 1, len(users))
}

func TestAssociationAdd(t *testing.T) {
	var user models.User
	err := db.Take(&user, "id = ?", "1").Error
	assert.Nil(t, err)

	var product models.Product
	err = db.Take(&product, "id = ?", "P002").Error
	assert.Nil(t, err)

	err = db.Model(&product).Association("LikedByUsers").Append(&user)
	assert.Nil(t, err)
}

func TestAssociationReplace(t *testing.T) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var user models.User
		err := tx.Take(&user, "id = ?", "1").Error
		assert.Nil(t, err)

		wallet := models.Wallet{
			UserId:  user.ID,
			Balance: 1000000,
		}

		err = tx.Model(&user).Association("Wallet").Replace(&wallet)
		return err
	})
	assert.Nil(t, err)
}

func TestAssociationDelete(t *testing.T) {
	var user models.User
	err := db.Take(&user, "id = ?", "3").Error
	assert.Nil(t, err)

	var product models.Product
	err = db.Take(&product, "id = ?", "P001").Error
	assert.Nil(t, err)

	err = db.Model(&product).Association("LikedByUsers").Delete(&user)
	assert.Nil(t, err)
}

func TestPreloadingHasManyWithCondition(t *testing.T) {
	var user []models.UserWallet
	err := db.Model(&models.UserWallet{}).Preload("Wallet", "Balance > ?", 50000).Find(&user).Error
	assert.Nil(t, err)
	b, _ := json.Marshal(user)
	fmt.Println(string(b))
}

func TestPreloadNestedWallet(t *testing.T)  {
	var wallet []models.Wallet
	err := db.Preload("User.Addresses").Find(&wallet, "balance = ?", 1000000).Error
	assert.Nil(t, err)
	b,_  := json.Marshal(wallet)
	fmt.Println(string(b))
}

func TestPreloadAll(t *testing.T)  {
	var wallet models.Wallet
	err := db.Preload(clause.Associations).Find(&wallet, "balance = ?", 1000000).Error
	assert.Nil(t, err)
	b,_  := json.Marshal(wallet)
	fmt.Println(string(b))
}

type dataSample struct {
	ufirst string
	epass string
	auid int
	address string
}
func TestInnerJoinRawQuery(t *testing.T)  {
	var ds1 []dataSample
	rows, _ := db.Table("users").Select("users.first_name, users.password,addresses.user_id, addresses.address").Joins("inner join addresses on addresses.user_id = users.id").Rows()
	defer rows.Close()
	for rows.Next() {
		var Tempds dataSample
		err := rows.Scan(&Tempds.ufirst, &Tempds.epass, &Tempds.auid, &Tempds.address)
		if err != nil {
            log.Panic(err)
        }
		ds1 = append(ds1, Tempds)
	}
	fmt.Println(ds1)
}

func TestLeftJoin(t *testing.T)  {
	var user models.User
	err := db.Joins("JOIN wallets ON wallets.user_id = users.id").Find(&user).Error
	assert.Nil(t,err)
	b, _ := json.Marshal(user)
	fmt.Println(string(b))
	
	users := []models.User{}
	err = db.Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
	b, _ = json.Marshal(user)
	assert.Equal(t, 6, len(users))
	fmt.Println(string(b))
}

func TestLeftJoinQuery(t *testing.T)  {
	var user []models.User
	err := db.Joins("join wallets on wallets.user_id = users.id").Find(&user).Error
	assert.Nil(t,err)

	users := []models.User{}
	err = db.Joins("Wallet").Find(&users).Error
	assert.Nil(t, err)
}

func TestJoinsQuery(t *testing.T) {
	var users []models.User
	err := db.Joins("join wallets on wallets.user_id = users.id").Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))

	users = []models.User{}
	err = db.Joins("Wallet").Find(&users).Error // left join
	assert.Nil(t, err)
	assert.Equal(t, 17, len(users))
}

func TestJoinWithCondition(t *testing.T) {
	var users []models.User
	err := db.Joins("join wallets on wallets.user_id = users.id AND wallets.balance > ?", 500000).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))

	users = []models.User{}
	err = db.Joins("Wallet").Where("Wallet.balance > ?", 500000).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 4, len(users))
}

type AggregationResult struct {
	TotalBalance int64
	MinBalance   int64
	MaxBalance   int64
	AvgBalance   float64
}

func TestCount(t *testing.T)  {
	var countUsers int64
	err := db.Model(&models.User{}).Joins("join wallets on wallets.user_id = users.id").Count(&countUsers).Error
	assert.Nil(t, err)
	assert.Equal(t, int64(5), countUsers)
}
func TestAggregation(t *testing.T) {
	var result AggregationResult
	err := db.Model(&models.Wallet{}).Select("sum(balance) as total_balance", "min(balance) as min_balance",
		"max(balance) as max_balance", "avg(balance) as avg_balance").Take(&result).Error
	assert.Nil(t, err)

	assert.Equal(t, int64(2200000), result.TotalBalance)
	assert.Equal(t, int64(50000), result.MinBalance)
	assert.Equal(t, int64(1000000), result.MaxBalance)
	assert.Equal(t, float64(440000.0000), result.AvgBalance)
}

func TestAggregationGroupByAndHaving(t *testing.T) {
	var results []AggregationResult
	err := db.Model(&models.Wallet{}).Select("sum(balance) as total_balance", "min(balance) as min_balance",
		"max(balance) as max_balance", "avg(balance) as avg_balance").
		Joins("User").Group("User.id").Having("sum(balance) > ?", 300000).
		Find(&results).Error
	fmt.Println(len(results))
	assert.Nil(t, err)
	assert.Equal(t, 2, len(results))
}

func TestContext(t *testing.T) {
	ctx := context.Background()

	var users []models.User
	err := db.WithContext(ctx).Find(&users).Error
	assert.Nil(t, err)
	assert.Equal(t, 3, len(users))
}

func BrokeWalletBalance(db *gorm.DB) *gorm.DB {
	return db.Where("balance = ?", 0)
}

func SultanWalletBalance(db *gorm.DB) *gorm.DB {
	return db.Where("balance > ?", 1000000)
}

func TestScopes(t *testing.T) {
	var wallets []models.Wallet
	err := db.Scopes(BrokeWalletBalance).Find(&wallets).Error
	assert.Nil(t, err)

	wallets = []models.Wallet{}
	err = db.Scopes(SultanWalletBalance).Find(&wallets).Error
	assert.Nil(t, err)
}

func TestConnectionPool(t *testing.T)  {
	// Lakukan operasi-operasi dengan database menggunakan db
    
    // Ambil statistik koneksi
	stats,_ := db.DB()
	stats2 := stats.Stats()

    // Tampilkan informasi koneksi
    fmt.Printf("Open connections: %d\n", stats2.OpenConnections)
    fmt.Printf("Idle connections: %d\n", stats2.Idle)
    // fmt.Printf("Lifetime of connections: %d\n", stats2.MaxLifetime)
    fmt.Printf("Lifetime of connections: %d\n", stats2.MaxOpenConnections)
}