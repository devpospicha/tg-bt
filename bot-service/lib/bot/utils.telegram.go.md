package bot

import (
	"bot-service/lib/services"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func EscapeMarkdownV2(text string) string {
	text = strings.ReplaceAll(text, `\`, `\\`)
	replacer := strings.NewReplacer(
		`_`, `\_`,
		`[`, `\[`,
		`]`, `\]`,
		`(`, `\(`,
		`)`, `\)`,
		`~`, `\~`,
		`>`, `\>`,
		`#`, `\#`,
		`+`, `\+`,
		`-`, `\-`, // Escape hyphen (-)
		`=`, `\=`,
		`|`, `\|`,
		`{`, `\{`,
		`}`, `\}`,
		`.`, `\.`, // Important for decimals in numbers like 20.00
		`!`, `\!`,
	)
	return replacer.Replace(text)
}

func (b *Bot) GenerateDateRangeButtons(startOffsetDays int, numberOfButtons int) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	now := time.Now()

	for i := 0; i < numberOfButtons; i++ {
		targetDate := now.AddDate(0, 0, -(startOffsetDays + i))

		dateString := targetDate.Format("02-01-2006") // Format as DD-MM-YYYY
		dateValue := targetDate.Format("02_01_2006")
		callbackData := fmt.Sprintf("report_date_%s", dateValue)

		button := tgbotapi.NewInlineKeyboardButtonData("ថ្ងៃទី"+dateString, callbackData)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(button))
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}
func (b *Bot) GenerateDateRangeButtonsBank(startOffsetDays int, numberOfButtons int) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton

	now := time.Now()

	for i := 0; i < numberOfButtons; i++ {
		targetDate := now.AddDate(0, 0, -(startOffsetDays + i))

		dateString := targetDate.Format("02-01-2006") // Format as DD-MM-YYYY
		dateValue := targetDate.Format("02_01_2006")
		callbackData := fmt.Sprintf("report_bank_date_%s", dateValue)

		button := tgbotapi.NewInlineKeyboardButtonData("ថ្ងៃទី"+dateString, callbackData)
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(button))
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

// ParseTransactionText parses a single block of transaction text.
func ParseTransactionText_(text string) (TransactionData, error) {
	data := TransactionData{
		RawText: text, // Store the original text for reference
	}

	// Define regular expressions for each piece of information
	// reAmount: Captures currency symbol (Group 1: ៛ or $), and amount (Group 2: numbers, commas, optional decimal)
	reAmount := regexp.MustCompile(`(៛|\$)([0-9,]+\.?[0-9]*)\s+paid`)

	// reSender: Captures the sender's name (Group 1) located after "paid by " and before " ("
	reSender := regexp.MustCompile(`paid by\s+([^\(]+?)\s+\(`)

	// reOn: Captures the date and time (Group 1) located between "on " and " via"
	// IMPORTANT: `(?s)` flag makes `.` (dot) match newline characters, crucial for multi-line dates.
	reOn := regexp.MustCompile(`(?s)on\s+(.+?)\s+via`)

	// reVia: Captures the payment method and location (Group 1) located after "via "
	// and before " Trx. ID:", " APV:", or the end of the string.
	reVia := regexp.MustCompile(`via\s+(.+?)(?:\s+Trx\. ID:|\s*APV:|$)`)

	// reTrxID: Captures the Transaction ID (Group 1) after "Trx. ID: "
	reTrxID := regexp.MustCompile(`Trx\. ID:\s+(\d+)`)

	// reAPV: Captures the APV code (Group 1) after "APV: "
	reAPV := regexp.MustCompile(`APV:\s+(\d+)`)

	var err error // Declare an error variable to handle parsing errors

	// 1. Parse Currency and Amount
	if match := reAmount.FindStringSubmatch(text); len(match) > 2 {
		data.Currency = match[1] // Assign "៛" or "$"

		// Clean amount string (remove commas) and convert to float64
		cleanAmountStr := strings.ReplaceAll(match[2], ",", "")
		data.Amount, err = strconv.ParseFloat(cleanAmountStr, 64)
		if err != nil {
			return TransactionData{}, fmt.Errorf("failed to parse amount '%s' to float64: %w", match[2], err)
		}
	} else {
		return TransactionData{}, fmt.Errorf("could not parse amount from text: %s", text)
	}

	// 2. Parse Sender
	if match := reSender.FindStringSubmatch(text); len(match) > 1 {
		data.Sender = strings.TrimSpace(match[1])
	} else {
		// If Sender is a mandatory field for your transactions, return an error here
		return TransactionData{}, fmt.Errorf("could not parse sender from text: %s", text)
	}

	// 3. Parse On (Date and Time)
	if match := reOn.FindStringSubmatch(text); len(match) > 1 {
		data.On = strings.TrimSpace(match[1])
	} else {
		return TransactionData{}, fmt.Errorf("could not parse date/time ('on') from text: %s", text)
	}

	// 4. Parse Via (Payment Method and Location)
	if match := reVia.FindStringSubmatch(text); len(match) > 1 {
		data.Via = strings.TrimSpace(match[1])
	} else {
		return TransactionData{}, fmt.Errorf("could not parse payment method ('via') from text: %s", text)
	}

	// 5. Parse Trx. ID (Optional field, no error if not found)
	if match := reTrxID.FindStringSubmatch(text); len(match) > 1 {
		data.TrxID = match[1]
	}

	// 6. Parse APV (Optional field, no error if not found)
	if match := reAPV.FindStringSubmatch(text); len(match) > 1 {
		data.APV = match[1]
	}

	// Final essential validation: Ensure all critical fields were parsed.
	// Amount and Currency are already checked in their parsing block.
	if data.Sender == "" || data.On == "" || data.Via == "" {
		return TransactionData{}, fmt.Errorf("missing essential transaction details (sender, date, or method) after initial parsing: %s", text)
	}

	return data, nil
}

// Regex patterns
var (
	// 1. Regex for "Received KHR" transactions (starts with "បានទទួល" and contains "រៀល")
	receivedKHRRegex = regexp.MustCompile(
		`^បានទទួល\s+([\d,]+)\s+រៀល\s+ពី\s+(.+?),\s+(ថ្ងៃទី.+?),\s+លេខយោង\s+(\d+),\s+នៅ\s+(.+?)\.$`)

	// 2. Regex for "Received USD" (starts with "បានទទួល" and contains "ដុល្លារ")
	receivedUSDKhmerRegex = regexp.MustCompile(
		`^បានទទួល\s+(\d+\.\d{2})\s+ដុល្លារ\s+ពី\s+(.+?),\s+(ថ្ងៃទី.+?),\s+លេខយោង\s+(\d+),\s+នៅ\s+(.+?)\.$`)

	// 3. Regex for "Paid USD" transactions
	paidUSDRelaxedRegex = regexp.MustCompile(
		`^\$(\d+\.\d{2}) paid by (.+?) \(\*\d{3}\) on (.+?), (\d{2}:\d{2}\s*(?:AM|PM)) via (.+?)(?:\s+at\s+(.+?))?\.\s*Trx\. ID: (\d+), APV: (\d+)\.$`)

	// 4. Regex for "Paid KHR" transactions
	paidKHRRelaxedRegex = regexp.MustCompile(
		`^៛([\d,]+) paid by (.+?) \(\*\d{3}\) on (.+?), (\d{2}:\d{2}\s*(?:AM|PM)) via (.+?)(?:\s+at\s+(.+?))?\.\s*Trx\. ID: (\d+), APV: (\d+)\.$`)
	// --- NEW REGEXES FOR WING BANK FORMAT (These remain the same) ---
	// 5. Regex for "Received Wing Bank KHR"
	// Group 1: Amount
	// Group 2: Sender Name
	// Group 3: Bank (e.g., Wing Bank (Cambodia) Plc) - Will be combined with Group 4 for 'Via'
	// Group 4: Method (e.g., តាមការស្កេន KHQR) - Will be combined with Group 3 for 'Via'
	// Group 5: Date
	// Group 6: Time
	// Group 7: Hash
	receivedWingKHRRegex = regexp.MustCompile(
		`^លោកអ្នកបានទទួលប្រាក់ចំនួន\s+([\d,]+)\s+រៀល\s+ពីឈ្មោះ\s+(.+?)\s+ធនាគារ\s+(.+?)\s+តាមការស្កេន\s+(.+?)\s+(ថ្ងៃទី\s+\S+\s+\S+\s+\S+)\s+ម៉ោង\s+(\S+)\s+\(Hash\.\s+([a-fA-F0-9]+)\)\.$`)

	// 6. Regex for "Bank USD"
	receivedWingUSDRegex = regexp.MustCompile(
		`^លោកអ្នកបានទទួលប្រាក់ចំនួន\s+(\d+\.\d{2})\s+\$\s+ពីឈ្មោះ\s+(.+?)\s+ធនាគារ\s+(.+?)\s+តាមការស្កេន\s+(.+?)\s+(ថ្ងៃទី\s+\S+\s+\S+\s+\S+)\s+ម៉ោង\s+(\S+)\s+\(Hash\.\s+([a-fA-F0-9]+)\)\.$`)

	//receivedWingUSDRegex = regexp.MustCompile(
	//	`^លោកអ្នកបានទទួលប្រាក់ចំនួន\s+(\d+\.\d{2})\s+ដុល្លារ\s+ពីឈ្មោះ\s+(.+?)\s+ធនាគារ\s+(.+?)\s+តាមការស្កេន\s+(.+?)\s+(ថ្ងៃទី\s+\d{1,2}\s+\S+\s+\d{4}​)\s+ម៉ោង\s+(\S+)\s+\(Hash\.\s+([a-fA-F0-9]+)\)\.$`)
)

// ParseTransactionText parses a raw transaction string into TransactionData.
// It attempts to match against different known transaction formats in a specific order.
func ParseTransactionText(rawText string) (TransactionData, error) {
	data := TransactionData{RawText: rawText} // Initialize with the original raw text

	var matches []string
	var err error

	// --- NEW: Handle Wing Bank "Received" formats first due to their unique starting phrase ---
	// This block is added *before* existing logic.
	if strings.HasPrefix(rawText, "លោកអ្នកបានទទួលប្រាក់ចំនួន") {
		if strings.Contains(rawText, "រៀល") {
			matches = receivedWingKHRRegex.FindStringSubmatch(rawText)
			if len(matches) > 0 {
				data.Currency = "៛"
				cleanAmountStr := strings.ReplaceAll(matches[1], ",", "")
				data.Amount, err = strconv.ParseFloat(cleanAmountStr, 64)
				if err != nil {
					return data, fmt.Errorf("Wing KHR parser: failed to parse amount '%s': %w", matches[1], err)
				}
				data.Sender = strings.TrimSpace(matches[2])

				// *** KEY CHANGE HERE: Combine matches[3] (Bank) and matches[4] (Method) for Via ***
				data.Via = fmt.Sprintf("%s %s", strings.TrimSpace(matches[3]), strings.TrimSpace(matches[4]))

				data.On = fmt.Sprintf("%s %s", strings.TrimSpace(matches[5]), strings.TrimSpace(matches[6]))
				data.TrxID = strings.TrimSpace(matches[7])
				data.APV = data.TrxID
				data.Receiver = ""
				return data, nil
			}
		} else if strings.Contains(rawText, "ដុល្លារ") {
			matches = receivedWingUSDRegex.FindStringSubmatch(rawText)
			if len(matches) > 0 {
				data.Currency = "$"
				amount, err := strconv.ParseFloat(matches[1], 64)
				if err != nil {
					return data, fmt.Errorf("Wing USD parser: failed to parse amount '%s': %w", matches[1], err)
				}
				data.Amount = amount
				data.Sender = strings.TrimSpace(matches[2])

				// *** KEY CHANGE HERE: Combine matches[3] (Bank) and matches[4] (Method) for Via ***
				data.Via = fmt.Sprintf("%s %s", strings.TrimSpace(matches[3]), strings.TrimSpace(matches[4]))

				data.On = fmt.Sprintf("%s %s", strings.TrimSpace(matches[5]), strings.TrimSpace(matches[6]))
				data.TrxID = strings.TrimSpace(matches[7])
				data.APV = data.TrxID
				data.Receiver = ""
				return data, nil
			}
		}

	}
	// --- ORIGINAL LOGIC RETAINED: Prioritize "Received" types first (now fallback for Wing) ---
	if strings.HasPrefix(rawText, "បានទទួល") { // This block handles generic "បានទទួល" (likely ACLEDA)
		// Distinguish between Received USD and Received KHR by currency symbol in the text
		if strings.Contains(rawText, "ដុល្លារ") {
			matches = receivedUSDKhmerRegex.FindStringSubmatch(rawText)
			if len(matches) > 0 {
				data.Currency = "$"
				amount, err := strconv.ParseFloat(matches[1], 64)
				if err != nil {
					return data, fmt.Errorf("Received USD (Khmer) parser: failed to parse amount '%s': %w", matches[1], err)
				}
				data.Amount = amount
				data.Sender = strings.TrimSpace(matches[2])
				data.On = matches[3]
				data.APV = matches[4]
				data.Receiver = matches[5]
				data.Via = "ACLEDA" // Assuming ACLEDA for this format
				data.TrxID = ""     // Not explicitly provided
				return data, nil
			}
		} else if strings.Contains(rawText, "រៀល") { // Assume KHR if not USD
			matches = receivedKHRRegex.FindStringSubmatch(rawText)
			if len(matches) > 0 {
				data.Currency = "៛"
				cleanAmountStr := strings.ReplaceAll(matches[1], ",", "")
				data.Amount, err = strconv.ParseFloat(cleanAmountStr, 64)
				if err != nil {
					return data, fmt.Errorf("Received KHR parser: failed to parse amount '%s': %w", matches[1], err)
				}
				data.Sender = strings.TrimSpace(matches[2])
				data.On = matches[3]
				data.APV = matches[4]
				data.Receiver = matches[5]
				data.Via = "ACLEDA" // Assuming ACLEDA for this format
				data.TrxID = ""     // Not explicitly provided
				return data, nil
			}
		}
	}

	// --- ORIGINAL LOGIC RETAINED: Then, try "Paid" types ---
	if strings.HasPrefix(rawText, "$") {
		matches = paidUSDRelaxedRegex.FindStringSubmatch(rawText)
		if len(matches) > 0 {
			data.Currency = "$"
			amount, err := strconv.ParseFloat(matches[1], 64)
			if err != nil {
				return data, fmt.Errorf("Paid USD parser: failed to parse amount '%s': %w", matches[1], err)
			}
			data.Amount = amount
			data.Sender = matches[2]
			data.On = fmt.Sprintf("%s, %s", matches[3], matches[4]) // Combine date and time
			data.Via = matches[5]
			if len(matches) > 6 {
				data.Receiver = matches[6]
			} else {
				data.Receiver = ""
			}
			data.TrxID = matches[7]
			data.APV = matches[8]
			// Bank information not explicitly stored in TransactionData
			return data, nil
		}
	}

	if strings.HasPrefix(rawText, "៛") {
		matches = paidKHRRelaxedRegex.FindStringSubmatch(rawText)
		if len(matches) > 0 {
			data.Currency = "៛"
			cleanAmountStr := strings.ReplaceAll(matches[1], ",", "")
			data.Amount, err = strconv.ParseFloat(cleanAmountStr, 64)
			if err != nil {
				return data, fmt.Errorf("Paid KHR parser: failed to parse amount '%s': %w", matches[1], err)
			}
			data.Sender = matches[2]
			data.On = fmt.Sprintf("%s, %s", matches[3], matches[4]) // Combine date and time
			data.Via = matches[5]
			if len(matches) > 6 {
				data.Receiver = matches[6]
			} else {
				data.Receiver = ""
			}
			data.TrxID = matches[7]
			data.APV = matches[8]
			// Bank information not explicitly stored in TransactionData
			return data, nil
		}
	}

	// If no regex matches, return an error
	return data, fmt.Errorf("no matching transaction format found for: %s", rawText)
}

type ReportSummaryDTO struct {
	TotalUSD      float64 `json:"totalUSD"`
	TotalTrxUSD   int     `json:"totalTrxUSD"`
	TotalReil     float64 `json:"totalReil"`
	TotalTrxReil  int     `json:"totalTrxReil"`
	BankBreakdown map[string]map[string]struct {
		Total float64
		Count int
	} `json:"bankBreakdown"` // Added JSON tag for consistency
}

func FormatReportForTelegram(reportDTO *services.ReportSummaryDTO, date string) string {
	var sb strings.Builder

	// Start with the specific header for the bank summary section
	sb.WriteString(fmt.Sprintf("📊 ប្រតិបត្តិការណ៍សង្ខេប តាមធនាគារ \n-----------------------------------\n 🕑 `ថ្ងៃទី %s` \n", date))
	// Collect all unique transport names to ensure consistent ordering
	transportNames := make([]string, 0, len(reportDTO.BankBreakdown))
	for name := range reportDTO.BankBreakdown {
		transportNames = append(transportNames, name)
	}
	sort.Strings(transportNames) // Sort transport names alphabetically

	// Iterate through each transport name to build its summary
	for i, transportName := range transportNames {
		currencies := reportDTO.BankBreakdown[transportName]
		totalTrxForTransport := 0
		if usdSummary, ok := currencies["$"]; ok {
			totalTrxForTransport += usdSummary.Count
		}
		if khrSummary, ok := currencies["៛"]; ok {
			totalTrxForTransport += khrSummary.Count
		}
		cleanedName := formatTransportName(transportName)
		sb.WriteString(fmt.Sprintf("🏦 *`%s`* : សរុបប្រតិបត្តិការណ៍ %d\n", cleanedName, totalTrxForTransport))
		if usdSum, ok := currencies["$"]; ok {
			sb.WriteString(fmt.Sprintf("  $ (USD) : *`%.2f`* | ប្រតិបត្តិការណ៍ : %d\n", usdSum.Total, usdSum.Count))
		} else {
			sb.WriteString(fmt.Sprintf("  $ (USD) : *`%.2f`* | ប្រតិបត្តិការណ៍ : %d\n", 0.00, 0))
		}
		if khrSum, ok := currencies["៛"]; ok {
			sb.WriteString(fmt.Sprintf("  ៛ (KHR)  : *`%.2f`* | ប្រតិបត្តិការណ៍ : %d\n", khrSum.Total, khrSum.Count))
		} else {
			sb.WriteString(fmt.Sprintf("  ៛ (KHR)  : *`%.2f`* | ប្រតិបត្តិការណ៍ : %d\n", 0.00, 0))
		}
		if i < len(transportNames)-1 {
			sb.WriteString("--------------------\n")
		}
	}

	return EscapeMarkdownV2(sb.String()) // Apply markdown escaping before returning
}

func formatTransportName(rawName string) string {
	// Remove trailing _bot or Bot (case-insensitive)
	re := regexp.MustCompile(`(?i)(_bot|bot)$`)
	cleanName := re.ReplaceAllString(rawName, "")
	return cleanName
}
