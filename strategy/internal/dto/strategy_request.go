package dto

// StrategyRequestDTO — агрегат входных данных:
// - Header: данные из HTTP header
// - Body: данные из JSON body
type StrategyRequestDTO struct {
	Header StrategyHeaderDTO
	Body   StrategyRequestBody
}

type StrategyHeaderDTO struct {
	UUID string
}

// ===== BODY =====

type StrategyRequestBody struct {
	Application    Application   `json:"application"`
	Participants   Participants  `json:"participants"`
	Expense        float64       `json:"expense"`
	CrmSegment     string        `json:"crmSegment"`
	ProductCatalog []CatalogItem `json:"productsFromCatalog"`
	ExternalData   ExternalData  `json:"externalData"`
}

type Application struct {
	AppDate         string          `json:"appDate"`
	AppNumber       string          `json:"appNumber"`
	EntityId        string          `json:"entityId"`
	FlagSpecApp     bool            `json:"flagSpecApp"`
	Amount          float64         `json:"amount"`
	Currency        string          `json:"currency"`
	AskRequirements AskRequirements `json:"askRequirements"`
}

type AskRequirements struct {
	AskProduct      Product `json:"askProduct"`
	AskCreditPeriod int     `json:"askCreditPeriod"`
}

type Product struct {
	AskProductType int    `json:"askProductType"`
	AskProductCode string `json:"askProductCode"`
}

type Participants struct {
	Participant []Participant `json:"participant"`
}

type Participant struct {
	IDEPK            string        `json:"idEPK"` // строго string
	NaturalPerson    NaturalPerson `json:"naturalPerson"`
	Income           float64       `json:"income"`
	BorrowerCategory string        `json:"borrowerCategory"`
}

type NaturalPerson struct {
	CurrentPersonData PersonData `json:"currentPersonData"`
	Citizenship       string     `json:"citizenship"`
}

type PersonData struct {
	FirstName  string `json:"firstName"`
	LastName   string `json:"lastName"`
	MiddleName string `json:"middleName"`
	BirthDate  string `json:"birthDate"`
}

type CatalogItem struct {
	ProductCode string `json:"productCode"`
	ProductType int    `json:"productType"`
	MinTerm     int    `json:"minTerm"`
	MaxTerm     int    `json:"maxTerm"`
}

type ExternalData struct {
	IncomeService map[string]interface{} `json:"incomeService"`
	FeatureStore  map[string]interface{} `json:"featureStore"`
	Bki           map[string]interface{} `json:"bki"`
}
