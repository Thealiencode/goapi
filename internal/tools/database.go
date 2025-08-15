package tools

type LoginDetails struct {
	AuthToken string
	Username  string
}

type CoinDetails struct {
	Coins    int64
	Username string
}

type DataBaseInterface interface {
	GetUserLoginDetails(username string) *LoginDetails
	GetUserCoins(username string) *CoinDetails
	SetupDatabase() error
}

func NewDatabase() (*DataBaseInterface, error) {
	var database DataBaseInterface = &mockDb{}

	var err error = database.SetupDatabase()

	if err != nil {
		return nil, err
	}
	return &database, nil
}
