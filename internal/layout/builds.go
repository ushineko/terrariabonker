package layout

/*
The game builds this program has seen, as build keys (version.BuildKey: the
game's version and Steam's build id).

A build key is a lookup key -- into the version table, the anchors' ledgers, and
this machine's build decisions -- so it is declared once, here, and every table
names the constant. A misspelt literal is not an error anywhere: it is a key that
quietly matches nothing.
*/
const (
	// Build1457s24825745 is 1.4.5.7, the build the cheats were first derived on.
	Build1457s24825745 = "1.4.5.7+24825745"
	// Build1458s24893155 is 1.4.5.8, the build the .NET Framework entry was
	// measured on.
	Build1458s24893155 = "1.4.5.8+24893155"
	// Build1462s27049944 is 1.4.6.2, Steam's build from 2026-12 (spec 055).
	Build1462s27049944 = "1.4.6.2+27049944"
)

// SeenBuilds is every declared build key. A key in a table that is not one of
// these was spelt there rather than named.
var SeenBuilds = []string{Build1457s24825745, Build1458s24893155, Build1462s27049944}
