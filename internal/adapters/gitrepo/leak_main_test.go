package gitrepo

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases/leakcheck"
)

// go-git may start goroutines while it reads packs; none may outlive a read
// (constitution quality gate, research R13).
func TestMain(m *testing.M) { leakcheck.Main(m) }
