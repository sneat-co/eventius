module github.com/sneat-co/eventius/backend

go 1.26

require (
	github.com/crediterra/money v0.3.1
	github.com/dal-go/dalgo v0.63.0
	github.com/sneat-co/ext-eventius/backend v0.1.1
	github.com/sneat-co/sneat-core-modules v0.53.4
	github.com/sneat-co/sneat-go-core v0.60.3
	github.com/sneat-co/sneat-translations v0.9.7
	github.com/strongo/decimal v0.1.2
	github.com/strongo/i18n v0.8.15
	github.com/strongo/logus v0.4.1
)

require (
	github.com/RoaringBitmap/roaring/v2 v2.21.0 // indirect
	github.com/bits-and-blooms/bitset v1.24.4 // indirect
	github.com/dal-go/record v0.1.0
	github.com/mschoch/smat v0.2.0 // indirect
	github.com/sneat-co/ext-contactus/backend v0.1.2 // indirect
	github.com/strongo/analytics v0.2.5 // indirect
	github.com/strongo/random v0.0.1 // indirect
	github.com/strongo/slice v0.3.5 // indirect
	github.com/strongo/strongoapp v0.31.46 // indirect
	github.com/strongo/validation v0.0.10 // indirect
)

replace github.com/dal-go/record => ../../../dal-go/record

replace github.com/dal-go/dalgo => ../../../dal-go/dalgo

replace github.com/sneat-co/sneat-go-core => ../../sneat-go-core

replace github.com/strongo/strongoapp => ../../../strongo/strongoapp

replace github.com/sneat-co/sneat-core-modules => ../../sneat-core-modules

replace github.com/sneat-co/ext-contactus/backend => ../../ext-contactus/backend
