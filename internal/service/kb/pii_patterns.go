package kb

// PIIPatterns defines common PII detection patterns
var PIIPatterns = map[string]struct {
	Regex       string
	ColumnHints []string
	Description string
}{
	"email": {
		Regex:       `[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`,
		ColumnHints: []string{"email", "e-mail", "mail", "email_address"},
		Description: "Email addresses",
	},
	"phone": {
		Regex:       `(\+?1[-.\s]?)?\(?[0-9]{3}\)?[-.\s]?[0-9]{3}[-.\s]?[0-9]{4}`,
		ColumnHints: []string{"phone", "telephone", "mobile", "cell", "fax"},
		Description: "Phone numbers",
	},
	"ssn": {
		Regex:       `[0-9]{3}[-.\s]?[0-9]{2}[-.\s]?[0-9]{4}`,
		ColumnHints: []string{"ssn", "social", "social_security", "sin"},
		Description: "Social Security Numbers",
	},
	"credit_card": {
		Regex:       `(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|3[47][0-9]{13}|3(?:0[0-5]|[68][0-9])[0-9]{11}|6(?:011|5[0-9]{2})[0-9]{12})`,
		ColumnHints: []string{"credit", "card", "cc", "payment", "card_number"},
		Description: "Credit card numbers",
	},
	"name": {
		Regex:       ``,
		ColumnHints: []string{"name", "first_name", "last_name", "full_name", "customer_name", "employee_name"},
		Description: "Personal names",
	},
	"dob": {
		Regex:       ``,
		ColumnHints: []string{"dob", "birth", "birthdate", "date_of_birth", "birth_date"},
		Description: "Date of birth",
	},
	"address": {
		Regex:       ``,
		ColumnHints: []string{"address", "street", "city", "zip", "postal", "residence"},
		Description: "Physical addresses",
	},
	"passport": {
		Regex:       `[A-Z]{1,2}[0-9]{6,9}`,
		ColumnHints: []string{"passport", "passport_number", "travel_document"},
		Description: "Passport numbers",
	},
	"national_id": {
		Regex:       ``,
		ColumnHints: []string{"national_id", "id_number", "identity", "citizen_id"},
		Description: "National ID numbers",
	},
}
