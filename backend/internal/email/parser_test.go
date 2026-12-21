package email

import (
    "os"
    "testing"
)

func TestParseUnionBankEmail(t *testing.T) {
    file, err := os.Open("../../testdata/test_mail2.eml")
    if err != nil {
        t.Fatal(err)
    }
    defer file.Close()

    trans, err := ParseUnionBankEmail(file)
    if err != nil {
        t.Fatalf("ParseUnionBankEmail failed: %v", err)
    }

    t.Logf("Parsed transaction: %+v", trans)

    if trans.Payee != "STAR BAZ" {
        t.Errorf("unexpected payee: %s", trans.Payee)
    }

    if trans.Amount != 28377 {
        t.Errorf("unexpected amount: %d", trans.Amount)
    }

    if trans.RRN != "672082077653" {
        t.Errorf("unexpected RRN: %s", trans.RRN)
    }
}