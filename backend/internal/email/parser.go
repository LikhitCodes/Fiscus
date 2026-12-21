package email

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"

	htmlparser "golang.org/x/net/html"
)

// structure is defined in types.go
// Payee, Amount, Channel, ID/RRN, Status, Date, Account

// Parse the mail and get msg which contains header and body
func ReadMail(r io.Reader) (*mail.Message, error) {
	msg, err := mail.ReadMessage(r)
	if err != nil {
		return nil, err
	}
	return msg, nil
}

// Parse the mail according to the mediatype(multipart) and return type and boundary
func ParseContentType(msg *mail.Message) (string, map[string]string, error) {
	contentType := msg.Header.Get("Content-Type")
	mediatype, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", nil, err
	}
	return mediatype, params, nil
}

// read each multipart, on text/html part convert body to string and return
func ReadBody(msg *mail.Message, mediaType string, params map[string]string) (string, error) {
	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(msg.Body, params["boundary"])
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				return "", fmt.Errorf("no HTML body found")
			}
			if err != nil {
				return "", err
			}
			partType := part.Header.Get("Content-Type")
			partMediaType, _, err := mime.ParseMediaType(partType)
			if err != nil {
				return "", err
			}
			if partMediaType == "text/html" {
				body, err := io.ReadAll(part)
				if err != nil {
					return "", err
				}
				return string(body), nil
			}
		}
	}
	return "", fmt.Errorf("unsupported email format: %s", mediaType)
}

// convert the html tag string to pure text string
func HtmlToText(htmlBody string) (string, error) {
	doc, err := htmlparser.Parse(strings.NewReader(htmlBody))
	if err != nil {
		return "", fmt.Errorf("parsing HTML body: %w", err)
	}
	var data string
	var parseHtml func(n *htmlparser.Node)
	parseHtml = func(n *htmlparser.Node) {

		if n.Type == htmlparser.TextNode {
			data += n.Data
		}
		// if n.Type == htmlparser.ElementNode && n.Data == "br" {
		// 	data += "\n"
		// }
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			parseHtml(child)
		}
		// if n.Type == htmlparser.ElementNode && (n.Data == "div" || n.Data=="p") {
		// 	data += "\n"
		// }
	}
	parseHtml(doc)
	return data, nil
}

// from the entire string just extract the essential 7 points
func extractDetails(emailBody string) (string, error) {
	start := strings.Index(emailBody, "1. ")
	end := strings.Index(emailBody, "If you have not initiated this transaction")
	if start == -1 || end == -1 || start >= end {
		return "", fmt.Errorf("transaction details section not found")
	}
	mainData := emailBody[start:end]
	mainData = strings.TrimSpace(mainData)
	return mainData, nil
}

// Orchestrate for union bank
func ParseUnionBankEmail(r io.Reader) (Transaction, error) {
	mailMessage, err := ReadMail(r)
	if err != nil {
		return Transaction{}, fmt.Errorf("reading email: %w", err)
	}

	mediaType, params, err := ParseContentType(mailMessage)
	if err != nil {
		return Transaction{}, fmt.Errorf("parsing content type: %w", err)
	}

	mailHTMLPart, err := ReadBody(mailMessage, mediaType, params)
	if err != nil {
		return Transaction{}, fmt.Errorf("reading email body: %w", err)
	}

	textualData, err := HtmlToText(mailHTMLPart)
	if err != nil {
		return Transaction{}, fmt.Errorf("converting HTML to text: %w", err)
	}

	mainData, err := extractDetails(textualData)
	if err != nil {
		return Transaction{}, fmt.Errorf("extracting transaction details: %w", err)
	}

	trans, err := createStructData(mainData)
	if err != nil {
		return Transaction{}, fmt.Errorf("creating transaction: %w", err)
	}

	return trans, nil
}
