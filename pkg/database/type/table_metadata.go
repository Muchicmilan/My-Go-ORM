package _type

/*
Building an ORM entity in this library requires the following information:
	Table Name attribute named '_' type TableName annotated as `table:{string}`
	Building fields that reflects database models attributes is as follows
		`db:` - is the tags marker
		then follow the values
		first string is the name of the field in the database e.g if in the database we have a field named 'status'
		in the go struct it would be `db:status`
		after that additional attributes can be added as needed in no particular order (auto_increment, primary_key)
			TODO add maybe types, foreign keys etc.
		a properly constructed field would look something like this `db:id,primary_key` comma separated
It is important that your struct implements the DatabaseEntity interface otherwise it would throw a compile time error
of mismatched types
For now using the types generated,default etc. will be handled by your database and not within this library
Currently generated columns cover both using a function in the database when inserting and auto_increment (depending on the db config)
Default columns can be edited, generated cannot
*/

type TableMetadata struct {
	TableName         string
	Columns           []string
	PrimaryKeyColumns []string
	GeneratedColumns  []string
	DefaultColumns    []string
}

type TableMetadataType string

const (
	Primary   TableMetadataType = "primary_key"
	Generated TableMetadataType = "generated"
	Default   TableMetadataType = "default"
)
