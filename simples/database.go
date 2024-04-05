package simples

type Database struct {
	Name string
}

type DatabasePostgresql Database
type DatabaseMongoDB Database

type DatabaseRepository struct {
	DatabasePostgresql *DatabasePostgresql
	DatabaseMongoDB    *DatabaseMongoDB
}

func NewDatabasePostgreSQL() *DatabasePostgresql {
	// return &Database{
	// 	Name: "postgresql",
	// }
	return &DatabasePostgresql{
		Name: "postgresql",
	}
}

func NewDatabaseMongoDb() *DatabaseMongoDB {
	return &DatabaseMongoDB{
		Name: "mongodb",
	}
}

func NewDatabaseRepository(postgreSQl *DatabasePostgresql, mongodb *DatabaseMongoDB) *DatabaseRepository {
	return &DatabaseRepository{
		DatabasePostgresql: postgreSQl,
		DatabaseMongoDB:    mongodb,
	}
}
