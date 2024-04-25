CREATE TABLE category(
    id      int not null AUTO_INCREMENT,
    name    varchar(255)    not null,
    primary key(id)
)
-- migrate -database "mysql://root:password@tcp(localhost:3306)/database_migration" -path db/migrations up
-- migrate -database "mysql://root:password@tcp(localhost:3306)/database_migration" -path db/migrations down