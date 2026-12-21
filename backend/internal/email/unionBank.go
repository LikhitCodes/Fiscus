package email

import(
	"strings"
	"strconv"
	"time"
	"fmt"
)

//Convert the arbitary string into struct values
func createStructData(mainData string) (Transaction, error) {
	var trans Transaction
	Payee := mainData[strings.Index(mainData, "1. Payee Name :")+1+len("1. Payee Name :") : strings.Index(mainData, "2. ")]
	trans.Payee = strings.TrimSpace(Payee)

	Amount := mainData[strings.Index(mainData, "2. Amount :")+1+len("2. Amount :") : strings.Index(mainData, "3. ")]
	amountText := strings.TrimSpace(strings.TrimPrefix(Amount, "Rs. "))
	parts := strings.Split(amountText, ".")
	rupees, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return trans, fmt.Errorf("parsing rupees: %w", err)
	}
	paise, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return trans, fmt.Errorf("parsing paise: %w", err)
	}
	trans.Amount = rupees*100+paise

	Channel := mainData[strings.Index(mainData, "3. Channel :")+1+len("3. Channel :") : strings.Index(mainData, "4. ")]
	trans.Channel = strings.TrimSpace(Channel)

	RRN := mainData[strings.Index(mainData, "4. Transaction ID/RRN :")+1+len("4. Transaction ID/RRN :") : strings.Index(mainData, "5. ")]
	trans.RRN = strings.TrimSpace(RRN)

	Status := mainData[strings.Index(mainData, "5. Transaction Status :")+1+len("5. Transaction Status :") : strings.Index(mainData, "6. ")]
	trans.Status = strings.TrimSpace(Status)

	Date := mainData[strings.Index(mainData, "6. Transaction Date and Time :")+1+len("6. Transaction Date and Time :") : strings.Index(mainData, "7. ")]
	layout := "02-01-2006 15:04:05"
	ist,err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
    	return trans, fmt.Errorf("loading timezone: %w", err)
	}
	timeIst,err := time.ParseInLocation(layout,strings.TrimSpace(Date),ist)
	if err != nil {
    	return trans, fmt.Errorf("parsing transaction date: %w", err)
	}
	trans.Date = timeIst

	Account := mainData[strings.Index(mainData, "7. Debit Account Number :")+1+len("Debit Account Number :") : ]
	trans.AccountSuffix = Account

	return trans,nil
}