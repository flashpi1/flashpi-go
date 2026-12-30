# Changelog

## [0.4.0](https://github.com/flashpi1/flashpi-go/compare/v0.3.1...v0.4.0) (2026-12-30)


### Features

* links to ask an issuer's holder for the signature, and the events before it expires ([5ffb65c](https://github.com/flashpi1/flashpi-go/commit/5ffb65c469caf2294a8aaf663d2cf03a17a34033))
* links to ask an issuer's holder for the signature, and the events before it expires ([f77ba27](https://github.com/flashpi1/flashpi-go/commit/f77ba27cda24571c2231dbcd98cbe0659b2de3db))

## [0.3.1](https://github.com/flashpi1/flashpi-go/compare/v0.3.0...v0.3.1) (2026-12-03)


### Bug fixes

* **types:** add the error codes of the SRI rules checked at issue ([0cf958a](https://github.com/flashpi1/flashpi-go/commit/0cf958a09478a2ce79d23b44a956b7de2f97e32c))
* **types:** the error codes of the SRI rules checked at issue ([77b4e93](https://github.com/flashpi1/flashpi-go/commit/77b4e9356bb42f11282f28624338d2933ab381de))

## [0.3.0](https://github.com/flashpi1/flashpi-go/compare/v0.2.3...v0.3.0) (2026-12-03)


### Features

* bulk exports and certificate deletion ([51333fb](https://github.com/flashpi1/flashpi-go/commit/51333fbe23bf26ced80d3b148b0d19521a5a30d7))
* **certificates:** delete a certificate ([2821d3c](https://github.com/flashpi1/flashpi-go/commit/2821d3cfae12a124a77aa0de7fb4408f84cc0554))
* **exports:** export an issuer's documents in bulk ([51e3762](https://github.com/flashpi1/flashpi-go/commit/51e37629a3ed9c608857f963920206b49b46eddd))

## [0.2.3](https://github.com/flashpi1/flashpi-go/compare/v0.2.2...v0.2.3) (2026-12-01)


### Bug fixes

* **types:** add the billing error codes insufficient_credits and credits_frozen ([5a5cc27](https://github.com/flashpi1/flashpi-go/commit/5a5cc27af6cb43551f7c0620dbaf8a5ce7412aa6))
* **types:** add the billing error codes insufficient_credits and credits_frozen ([768910a](https://github.com/flashpi1/flashpi-go/commit/768910a326e810df8ec52617df461d65e1b61f2f))

## [0.2.2](https://github.com/flashpi1/flashpi-go/compare/v0.2.1...v0.2.2) (2026-12-01)


### Bug fixes

* **types:** sync the API contract of 2026-12-01 ([0013612](https://github.com/flashpi1/flashpi-go/commit/00136126b770989bb79c0bd5a8c8a80101c406c7))

## [0.2.1](https://github.com/flashpi1/flashpi-go/compare/v0.2.0...v0.2.1) (2026-11-25)


### Bug fixes

* **types:** add certificate warnings and the API's new codes ([a3b6f0e](https://github.com/flashpi1/flashpi-go/commit/a3b6f0e04c71422c205b8add7b847dd5cbbe5903))

## [0.2.0](https://github.com/flashpi1/flashpi-go/compare/v0.1.0...v0.2.0) (2026-11-18)


### ⚠ BREAKING CHANGES

* **types:** DocumentPayment.Amount and WithholdingPayment.Amount are now *string. Write Amount: new("1.15") instead of Amount: "1.15"; leave it nil on the last payment to let Flashpi fill in the rest of the total.

### Features

* **types:** let the last payment leave out its amount ([791170f](https://github.com/flashpi1/flashpi-go/commit/791170ff735d3408d0e983f7fa73a7b95ac5db25))

## 0.1.0 (2026-11-14)


### Features

* add the client, the request engine and every operation ([58718c3](https://github.com/flashpi1/flashpi-go/commit/58718c347f31e4da3e826b54e7cfdce34b843b33))
* add the errors ([9aa68e4](https://github.com/flashpi1/flashpi-go/commit/9aa68e418c7e66268500b5fca09f4eeb1ad1cc2d))
* generate the API's Go types from the OpenAPI contract ([c933d5b](https://github.com/flashpi1/flashpi-go/commit/c933d5bbf061afb4320dd0e47349fe5c37909349))
* give SendEmail an optional body and cap the size of answers ([5899642](https://github.com/flashpi1/flashpi-go/commit/5899642882ef04f9298efdc9e7ae267670d6a647))
* the Go SDK ([ec04407](https://github.com/flashpi1/flashpi-go/commit/ec044075346e47093078ebe0683b2b6fcd838fd1))
* verify the webhooks Flashpi sends ([81b0858](https://github.com/flashpi1/flashpi-go/commit/81b0858cca44a9ab1134e406c51af022435d1fd5))


### Bug fixes

* check the text of a body before encoding it, also on Go 1.27 ([11f85c1](https://github.com/flashpi1/flashpi-go/commit/11f85c1216e7d3b629b41c6b10ff389bc952b321))
* **openapi:** refuse member names that could end a struct tag ([85c03ce](https://github.com/flashpi1/flashpi-go/commit/85c03ce7da854a575e78ab2a387beac48fa4f902))
* **openapi:** type whole-number counters as int and pin every shared enum ([a89e4ca](https://github.com/flashpi1/flashpi-go/commit/a89e4cab3c6c70067f0ab2a38b90cebc74e30f39))
* read Problem Details only when their code is a string ([6a2a0d8](https://github.com/flashpi1/flashpi-go/commit/6a2a0d890cefceeeb4044bd65b8f7cbbbafdff25))
* refuse what cannot be sent as given, and never retry an answer that arrived ([861df83](https://github.com/flashpi1/flashpi-go/commit/861df835daa54e6666a2349e1554a6c7d6dc38e1))
