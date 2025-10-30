package types

type Record struct {
	FirstName string
	LastName  string
	Email     string
	Gender    string
	IpAddress string
	Index     int
}

type ProcessedRecord struct {
	Domain           string
	CustomerQuantity uint64
}

type ProcessorOptions struct {
	Sort    *string
	Workers *int
}
