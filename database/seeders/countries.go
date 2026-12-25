package seeders

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

type countrySeed struct{ name, code, phone string }

var countries = []countrySeed{
	{"Afghanistan", "AF", "+93"}, {"Albania", "AL", "+355"}, {"Algeria", "DZ", "+213"},
	{"Andorra", "AD", "+376"}, {"Angola", "AO", "+244"}, {"Argentina", "AR", "+54"},
	{"Armenia", "AM", "+374"}, {"Australia", "AU", "+61"}, {"Austria", "AT", "+43"},
	{"Azerbaijan", "AZ", "+994"}, {"Bahrain", "BH", "+973"}, {"Bangladesh", "BD", "+880"},
	{"Belarus", "BY", "+375"}, {"Belgium", "BE", "+32"}, {"Bolivia", "BO", "+591"},
	{"Bosnia and Herzegovina", "BA", "+387"}, {"Brazil", "BR", "+55"}, {"Bulgaria", "BG", "+359"},
	{"Cambodia", "KH", "+855"}, {"Cameroon", "CM", "+237"}, {"Canada", "CA", "+1"},
	{"Chile", "CL", "+56"}, {"China", "CN", "+86"}, {"Colombia", "CO", "+57"},
	{"Costa Rica", "CR", "+506"}, {"Croatia", "HR", "+385"}, {"Cuba", "CU", "+53"},
	{"Cyprus", "CY", "+357"}, {"Czechia", "CZ", "+420"}, {"Denmark", "DK", "+45"},
	{"Dominican Republic", "DO", "+1"}, {"Ecuador", "EC", "+593"}, {"Egypt", "EG", "+20"},
	{"El Salvador", "SV", "+503"}, {"Estonia", "EE", "+372"}, {"Ethiopia", "ET", "+251"},
	{"Finland", "FI", "+358"}, {"France", "FR", "+33"}, {"Georgia", "GE", "+995"},
	{"Germany", "DE", "+49"}, {"Ghana", "GH", "+233"}, {"Greece", "GR", "+30"},
	{"Guatemala", "GT", "+502"}, {"Honduras", "HN", "+504"}, {"Hong Kong", "HK", "+852"},
	{"Hungary", "HU", "+36"}, {"Iceland", "IS", "+354"}, {"India", "IN", "+91"},
	{"Indonesia", "ID", "+62"}, {"Iran", "IR", "+98"}, {"Iraq", "IQ", "+964"},
	{"Ireland", "IE", "+353"}, {"Israel", "IL", "+972"}, {"Italy", "IT", "+39"},
	{"Japan", "JP", "+81"}, {"Jordan", "JO", "+962"}, {"Kazakhstan", "KZ", "+7"},
	{"Kenya", "KE", "+254"}, {"Kuwait", "KW", "+965"}, {"Latvia", "LV", "+371"},
	{"Lebanon", "LB", "+961"}, {"Libya", "LY", "+218"}, {"Lithuania", "LT", "+370"},
	{"Luxembourg", "LU", "+352"}, {"Malaysia", "MY", "+60"}, {"Malta", "MT", "+356"},
	{"Mexico", "MX", "+52"}, {"Moldova", "MD", "+373"}, {"Morocco", "MA", "+212"},
	{"Nepal", "NP", "+977"}, {"Netherlands", "NL", "+31"}, {"New Zealand", "NZ", "+64"},
	{"Nigeria", "NG", "+234"}, {"Norway", "NO", "+47"}, {"Oman", "OM", "+968"},
	{"Pakistan", "PK", "+92"}, {"Palestine", "PS", "+970"}, {"Panama", "PA", "+507"},
	{"Paraguay", "PY", "+595"}, {"Peru", "PE", "+51"}, {"Philippines", "PH", "+63"},
	{"Poland", "PL", "+48"}, {"Portugal", "PT", "+351"}, {"Qatar", "QA", "+974"},
	{"Romania", "RO", "+40"}, {"Russia", "RU", "+7"}, {"Saudi Arabia", "SA", "+966"},
	{"Senegal", "SN", "+221"}, {"Serbia", "RS", "+381"}, {"Singapore", "SG", "+65"},
	{"Slovakia", "SK", "+421"}, {"Slovenia", "SI", "+386"}, {"Somalia", "SO", "+252"},
	{"South Africa", "ZA", "+27"}, {"South Korea", "KR", "+82"}, {"Spain", "ES", "+34"},
	{"Sri Lanka", "LK", "+94"}, {"Sudan", "SD", "+249"}, {"Sweden", "SE", "+46"},
	{"Switzerland", "CH", "+41"}, {"Syria", "SY", "+963"}, {"Taiwan", "TW", "+886"},
	{"Tanzania", "TZ", "+255"}, {"Thailand", "TH", "+66"}, {"Tunisia", "TN", "+216"},
	{"Turkey", "TR", "+90"}, {"Uganda", "UG", "+256"}, {"Ukraine", "UA", "+380"},
	{"United Arab Emirates", "AE", "+971"}, {"United Kingdom", "GB", "+44"},
	{"United States", "US", "+1"}, {"Uruguay", "UY", "+598"}, {"Uzbekistan", "UZ", "+998"},
	{"Venezuela", "VE", "+58"}, {"Vietnam", "VN", "+84"}, {"Yemen", "YE", "+967"},
	{"Zambia", "ZM", "+260"}, {"Zimbabwe", "ZW", "+263"},
}

// countriesSeeder is safe to re-run: existing country codes are left untouched.
func countriesSeeder(ctx context.Context) error {
	rows := make([]string, len(countries))
	args := make([]any, 0, len(countries)*3)
	for i, c := range countries {
		rows[i] = "(?, ?, ?, now(), now())"
		args = append(args, c.name, c.code, c.phone)
	}

	_, err := db.Exec(ctx,
		"insert ignore into countries (country_name, country_code, phone_extension, created_at, updated_at) values "+
			strings.Join(rows, ", "),
		args...)
	return err
}
