package model

import (
	"reflect"
	"testing"

	"github.com/IT-TEPPEN/auth/internal/site/domain/internal/value"
)

func TestChangesMakeEvents(t *testing.T) {
	id, _ := value.NewID(1)
	url, _ := value.NewURL("https://example.com")
	by, _ := value.NewAccountID(9)

	site, err := NewSite(id, url, by)
	if err != nil {
		t.Fatal(err)
	}
	site.Delete(by)
	want := []Event{SiteCreated{By: by, Site: id, URL: url}, SiteDeleted{By: by, Site: id, URL: url}}
	if got := site.Events(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %+v, want %+v", got, want)
	}
	if got := RestoreSite(id, url).Events(); len(got) != 0 {
		t.Errorf("restored site has events: %+v", got)
	}
}
