package value

// ConsentID names a person's consent to an app: there is one for each pair.
type ConsentID struct {
	app     AppID
	account AccountID
}

func NewConsentID(app AppID, account AccountID) (ConsentID, error) {
	switch {
	case app.IsZero():
		return ConsentID{}, ErrInvalidAppID
	case account.IsZero():
		return ConsentID{}, ErrInvalidAccountID
	}
	return ConsentID{app: app, account: account}, nil
}

func (id ConsentID) App() AppID { return id.app }

func (id ConsentID) Account() AccountID { return id.account }
