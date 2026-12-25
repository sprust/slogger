package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/go-jet/jet/v2/generator/metadata"
	jetmysqlgen "github.com/go-jet/jet/v2/generator/mysql"
	"github.com/go-jet/jet/v2/generator/template"
	jetmysql "github.com/go-jet/jet/v2/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"

	"slogger/internal/config"
)

const outputDir = "./internal/platform/mysql/gen"

var skippedTables = map[string]bool{
	"migrations":  true,
	"failed_jobs": true,
}

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "failed to load .env: %v\n", err)
		os.Exit(1)
	}

	conf := config.Get().Mysql()

	port := 3306

	if conf.Port() != "" {
		parsedPort, err := strconv.Atoi(conf.Port())

		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid MYSQL_PORT %q: %v\n", conf.Port(), err)
			os.Exit(1)
		}

		port = parsedPort
	}

	if err := os.RemoveAll(outputDir); err != nil {
		fmt.Fprintf(os.Stderr, "failed to clean %s: %v\n", outputDir, err)
		os.Exit(1)
	}

	dbConn := jetmysqlgen.DBConnection{
		Host:     conf.Host(),
		Port:     port,
		User:     conf.Username(),
		Password: conf.Password(),
		DBName:   conf.Database(),
	}

	genTemplate := template.Default(jetmysql.Dialect).
		UseSchema(func(schemaMetaData metadata.Schema) template.Schema {
			return template.DefaultSchema(schemaMetaData).
				UsePath("").
				UseModel(
					template.DefaultModel().
						UseTable(func(table metadata.Table) template.TableModel {
							if skippedTables[table.Name] {
								return template.TableModel{Skip: true}
							}

							return template.DefaultTableModel(table)
						}),
				).
				UseSQLBuilder(
					template.DefaultSQLBuilder().
						UseTable(func(table metadata.Table) template.TableSQLBuilder {
							if skippedTables[table.Name] {
								return template.TableSQLBuilder{Skip: true}
							}

							return template.DefaultTableSQLBuilder(table)
						}),
				)
		})

	if err := jetmysqlgen.Generate(outputDir, dbConn, genTemplate); err != nil {
		fmt.Fprintf(os.Stderr, "jet generation failed: %v\n", err)
		os.Exit(1)
	}
}
