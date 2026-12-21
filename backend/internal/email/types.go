package email

import(
	"time"
)

//the structure to store the parsed data into
type Transaction struct {
	Payee         string
	Amount        int64
	Channel       string
	RRN           string
	Status        string
	Date          time.Time
	AccountSuffix string
}