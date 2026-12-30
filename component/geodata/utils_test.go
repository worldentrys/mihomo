package geodata

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/metacubex/mihomo/component/geodata/router"

	"github.com/stretchr/testify/assert"
)

type countingLoader struct {
	LoaderImplementation
	loads     *atomic.Int32
	collected *atomic.Int32
}

func (l countingLoader) LoadSiteByPath(_, _ string) ([]*router.Domain, error) {
	l.loads.Add(1)
	domain := &router.Domain{
		Type:      router.Domain_Domain,
		Value:     "example.org",
		Attribute: []*router.Domain_Attribute{{Key: "ads"}},
	}
	runtime.SetFinalizer(domain, func(*router.Domain) { l.collected.Add(1) })
	return []*router.Domain{domain}, nil
}

func TestLoadGeoSiteMatcherReleasesRawList(t *testing.T) {
	var loads, collected atomic.Int32
	RegisterGeoDataLoaderImplementationCreator("counting", func() LoaderImplementation {
		return countingLoader{loads: &loads, collected: &collected}
	})
	oldLoader := LoaderName()
	SetLoader("counting")
	t.Cleanup(func() {
		SetLoader(oldLoader)
		delete(loaders, "counting")
		ClearGeoSiteCache()
	})
	ClearGeoSiteCache()

	matcher, err := LoadGeoSiteMatcher("test")
	assert.NoError(t, err)
	assert.True(t, matcher.ApplyDomain("www.example.org"))
	assert.EqualValues(t, 1, loads.Load())

	assert.Eventually(t, func() bool {
		runtime.GC()
		return collected.Load() == 1
	}, 5*time.Second, 10*time.Millisecond, "raw domain list is still referenced")

	// the matcher itself stays cached
	again, err := LoadGeoSiteMatcher("test")
	assert.NoError(t, err)
	assert.Same(t, matcher, again)
	assert.EqualValues(t, 1, loads.Load())

	// another matcher of the same list loads it again
	ads, err := LoadGeoSiteMatcher("test@ads")
	assert.NoError(t, err)
	assert.True(t, ads.ApplyDomain("example.org"))
	assert.EqualValues(t, 2, loads.Load())
}
