# Approved source findings

The user approved these 123 exact findings on 2026-09-12.
On 2026-10-13, `scripts/move_source_reviews.go` moved 68 of them to new line numbers & file hashes.
It moves a finding only when its code & surrounding lines are unchanged, and it changed no reason.
On 2026-10-14, the comment sweep moved 80 more the same way. It also re-pinned the anonymous field decoder finding in `internal/apijson/decoder.go` by hand, because only its `// ignore errors` comment left the excerpt. Its reason is unchanged.
3 records name `cmd/reproducible-build/upload_test.go`, which no longer exists, so nothing can match them.
On 2026-10-13, 5 findings in `internal/scripttest` were reviewed and added. Each runs only in tests, with input the test controls.
On 2026-10-15, the CodeQL 2.27.2 update changed 1 line in `internal/scripttest/codeql_security_test.go`. The same script moved its 2 findings to the new file hash. Their code & reasons are unchanged.
On 2026-10-15, 4 findings in `cmd/api-coverage/main.go` were reviewed and added. The API coverage check reads the spec file or URL that its runner chooses.
On 2026-10-15, the API port moved 46 findings the same way, 4 in `xtweet.go`, 6 in `xuser.go`, 4 in `xlist.go` and 32 in `shared/shared.go`. Their code & reasons are unchanged.
On 2026-10-15, 4 findings in `shared/shared.go` were reviewed and added. They are the As variant conversions of the 2 Community unions, with the reason the other generated As methods carry.
On 2026-10-15, 24 findings in `xanalysis.go` were reviewed and added. They are the As variant conversions of the 2 answer unions in each of the 6 analysis responses, with the reason the other generated As methods carry.
On 2026-10-16, the API fields check moved the spec loader from `cmd/api-coverage/main.go` to `internal/apicheck/apicheck.go`. The 4 findings of the old file left with its code. The 1 finding gosec reports in the new file was reviewed with the reason the old file read finding carried.
On 2026-10-16, the field fixes moved 53 findings the same way in `shared/shared.go`, `xaccount.go`, `xlist.go`, `xtweet.go` and `xuser.go`. Their code & reasons are unchanged.
On 2026-10-17, the `OverrideVerifiedYear` field addition moved 36 findings in `shared/shared.go` to its new source hash.
On 2026-10-17, the embedded post fields and the bulk retry `AccountIDs` moved 39 findings the same way, in `shared/shared.go` and `xaccount.go`. Their code & reasons are unchanged.
On 2026-10-17, the bulk retry doc comment fix moved 3 findings in `xaccount.go` to its new file hash. Their code & reasons are unchanged.
On 2026-10-22, the `softIntervention` field, the `X-Xquik-SDK` header and its test moved 46 findings the same way, 32 in `shared/shared.go`, 4 in `xtweet.go`, 5 in `internal/requestconfig/requestconfig.go` and 1 in `client_test.go`. Their code & reasons are unchanged.
On 2026-10-22, the `SoftInterventionText` type moved 36 findings in `shared/shared.go` the same way. Their code & reasons are unchanged.
On 2026-11-03, the activity reads, the shadowban check and the post and profile fields moved 46 findings the same way, 36 in `shared/shared.go`, 6 in `xuser.go` and 4 in `xtweet.go`. Their code & reasons are unchanged.
On 2026-11-03, 4 findings in `activity.go` were reviewed and added. They are the As variant conversions of the results and credits unions of `ActivityLogRow`, with the reason the other generated As methods carry.
On 2026-11-03, the 5 shadowban checks moved 6 findings in `xuser.go` to its new file hash, through the same script. Their code, lines & reasons are unchanged.
On 2026-11-05, the API's new fields moved 34 findings the same way, 24 in `xanalysis.go`, 4 in `xtweet.go` and 6 in `xuser.go`. Their code & reasons are unchanged.
On 2026-11-06, the bookmark, block and mute writes moved 10 findings the same way, 4 in `xtweet.go` and 6 in `xuser.go`. Their code & reasons are unchanged.
On 2026-11-07, the insights & shadowban `limit` params moved 6 findings in `xuser.go` to its new file hash, through the same script. Their code, lines & reasons are unchanged.
On 2026-11-08, the image and topic filters moved 46 findings the same way, 36 in `shared/shared.go`, 4 in `xtweet.go` and 6 in `xuser.go`. Their code & reasons are unchanged.
On 2026-11-08, the follower audit moved 6 findings in `xuser.go` the same way. Their code & reasons are unchanged.
On 2026-11-08, the `Prefer` header on every write moved 10 findings the same way, 4 in `xtweet.go` and 6 in `xuser.go`. Their code & reasons are unchanged.
On 2026-11-08, the likers and batch comments moved 10 findings the same way, 4 in `xtweet.go` and 6 in `xuser.go`. Their code & reasons are unchanged.
On 2026-11-09, the X account connect links moved 7 findings the same way, 4 in `xaccountconnectionattempt.go` and 3 in `xaccount.go`. Their code & reasons are unchanged.
On 2026-11-09, 3 findings in `xaccount.go` were reviewed and added. They are the As variant conversions of `XAccountReauthResponseUnion`, with the reason the other generated As methods carry.
On 2026-11-13, the `hiddenTimeline` and `windowComplete` fields moved 50 findings the same way, 36 in `shared/shared.go`, 4 in `xtweet.go`, 6 in `xuser.go` and 4 in `xlist.go`, through a port of the same script whose fingerprints match all 170 records. Their code & reasons are unchanged.
On 2026-11-13, the `OwnThreads` mentions param moved 6 findings in `xuser.go` the same way. Their code & reasons are unchanged.
On 2026-11-13, the analysis `Topic`, `ImageShows`, `TopicFilter` and `ImageFilter` fields moved 24 findings in `xanalysis.go` the same way. Their code & reasons are unchanged.
On 2026-11-17, the analysis sources, `UnprocessedIDs` and `EndReason` fields and the CodeQL version floor moved 76 findings the same way, 24 in `xanalysis.go`, 36 in `shared/shared.go`, 4 in `xtweet.go`, 6 in `xuser.go`, 4 in `xlist.go` and 2 in `internal/scripttest/codeql_security_test.go`. Their code & reasons are unchanged.
On 2026-11-17, the release fixture's file overrides moved 8 findings in `internal/scripttest/release_local_test.go` and `internal/scripttest/temp_cleanup_test.go` the same way, and keeping the cleanup cases' check-local runs local moved 6 in `internal/scripttest/temp_cleanup_test.go` to its new file hash. Their code & reasons are unchanged.
On 2026-11-24, the `communityUnavailable` and `rankings` fields moved 40 findings the same way, 36 in `shared/shared.go` and 4 in `xtweet.go`. Their code & reasons are unchanged.
On 2026-11-30, the `workExperience` field moved 36 findings in `shared/shared.go` the same way. Their code & reasons are unchanged.
On 2026-12-16, the account, page budget and error fields moved 17 findings in 5 files. The reviewed code, surrounding lines and reasons stayed the same.
On 2026-12-19, the compose writing modes moved 3 findings in `compose.go`, and 2 findings in `compose.go` were reviewed and added. They are the As variant conversions of `ComposeNewResponseComposeWritingResult` and `ComposeNewResponseComposeGenerationResult`, with the reason the other generated As methods carry.
On 2026-12-22, `withScopedRedirects` moved 5 findings in `internal/requestconfig/requestconfig.go` to its new file hash. Their code, lines, and reasons are unchanged.
On 2026-12-24, the `Message` field of a post translation and a bio translation comment moved 10 findings the same way, 4 in `xtweet.go` and 6 in `xuser.go`. Their code, lines & reasons are unchanged.
On 2026-12-24, the `ManualUnlockConfirmed` field moved 6 findings in `xaccount.go` to its new file hash. Their code & reasons are unchanged.
Updated SHA-256 checksums and line numbers for unchanged reviewed excerpts in internal/requestconfig/requestconfig.go and internal/requestconfig/requestconfig_test.go after moving authentication header assignment into Execute past request validation.
On 2027-01-02, the `IsCopy` field moved 40 findings the same way, 36 in `shared/shared.go` and 4 in `xtweet.go`. Their code, surrounding lines & reasons are unchanged.
On 2027-01-02, the `SignInCredits` field moved 10 findings the same way, 4 in `xtweet.go` and 6 in `xuser.go`. Their code, surrounding lines & reasons are unchanged.
The temp cleanup tests have 6 reviewed findings for test-controlled script runners, executable fixtures, retained coverage files and restoring owner access to isolated module caches. Their records match the current source hashes and line numbers.
On 2027-01-02, automatic UUID v4 `Idempotency-Key` generation moved 5 findings in `internal/requestconfig/requestconfig.go` to its new file hash and line numbers. Their code and reasons are unchanged.
The checker retains every report and rejects new or changed findings.
The index contains SHA-256 digests of Go `%q` formatting for 8 strings.
Their order is rule, file, line, code, source hash, severity, confidence, details.
These records preserve the complete reviewed source excerpts and reasons.

## G115 in internal/encoding/json/decode_upstream_test.go:335

Upstream test-only custom byte marshaler. Callers supply bounded literal fixture values. Not used to validate security-sensitive input or included in library builds. This review does not claim the test helper validates arbitrary integer ranges.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: HIGH. Confidence: MEDIUM.
Finding: integer overflow conversion int64 -> byte

```go
334: 	}
335: 	*b = byteWithMarshalText(i)
336: 	return nil
```

## G115 in internal/encoding/json/decode_upstream_test.go:307

Upstream test-only custom byte marshaler. Callers supply bounded literal fixture values. Not used to validate security-sensitive input or included in library builds. This review does not claim the test helper validates arbitrary integer ranges.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: HIGH. Confidence: MEDIUM.
Finding: integer overflow conversion int64 -> byte

```go
306: 	}
307: 	*b = byteWithMarshalJSON(i)
308: 	return nil
```

## G115 in internal/encoding/json/decode_upstream_test.go:160

Upstream test-only custom byte marshaler. Callers supply bounded literal fixture values. Not used to validate security-sensitive input or included in library builds. This review does not claim the test helper validates arbitrary integer ranges.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: HIGH. Confidence: MEDIUM.
Finding: integer overflow conversion int -> uint8

```go
159: 	}
160: 	*u8 = u8marshal(n)
161: 	return nil
```

## G404 in internal/requestconfig/requestconfig.go:343

Bounded retry jitter, not a credential, key, authentication value, or security token. The arithmetic overflow was repaired and verified on ARM64 and AMD64. Cryptographic unpredictability is not a requirement for jitter.

Source SHA-256: `da21a66edc55f28a73f5b209e97f83a6e35bac386c2a37cc7f3ffdb4c2119166`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
342: 	delay := 500 * time.Millisecond << min(max(retryCount, 0), 4)
343: 	return delay - time.Duration(rand.Int63n(int64(delay/4)))
344: }
```

## G404 in internal/encoding/json/scanner_upstream_test.go:292

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
291: func genMap(n int) map[string]any {
292: 	f := int(math.Abs(rand.NormFloat64()) * math.Min(10, float64(n/2)))
293: 	if f > n {
```

## G404 in internal/encoding/json/scanner_upstream_test.go:277

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
276: func genArray(n int) []any {
277: 	f := int(math.Abs(rand.NormFloat64()) * math.Min(10, float64(n/2)))
278: 	if f > n {
```

## G404 in internal/encoding/json/scanner_upstream_test.go:267

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
266: 	for i := range c {
267: 		f := math.Abs(rand.NormFloat64()*64 + 32)
268: 		if f > 0x10ffff {
```

## G404 in internal/encoding/json/scanner_upstream_test.go:264

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
263: func genString(stddev float64) string {
264: 	n := int(math.Abs(rand.NormFloat64()*stddev + stddev/2))
265: 	c := make([]rune, n)
```

## G404 in internal/encoding/json/scanner_upstream_test.go:256

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
255: 	case 1:
256: 		return rand.NormFloat64()
257: 	case 2:
```

## G404 in internal/encoding/json/scanner_upstream_test.go:254

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
253: 	case 0:
254: 		return rand.Intn(2) == 0
255: 	case 1:
```

## G404 in internal/encoding/json/scanner_upstream_test.go:252

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
251: 	}
252: 	switch rand.Intn(3) {
253: 	case 0:
```

## G404 in internal/encoding/json/scanner_upstream_test.go:245

Retry jitter or randomized test fixture data. Values do not protect credentials, authenticate requests, or generate keys.

Source SHA-256: `7c20815e7d26acca191b85bf6c2ce560860b619531666781612f645f391be88c`
Severity: HIGH. Confidence: MEDIUM.
Finding: Use of weak random number generator (math/rand or math/rand/v2 instead of crypto/rand)

```go
244: 	if n > 1 {
245: 		switch rand.Intn(2) {
246: 		case 0:
```

## G101 in guestwallet.go:385

Public generated credential-storage notice, not a credential value.

Source SHA-256: `5c647a919b599d495c0d68381ebbc9e1e5d9ea8012963508a57296190c05adc1`
Severity: HIGH. Confidence: LOW.
Finding: Potential hardcoded credentials

```go
384: const (
385: 	GuestWalletTopupResponseCredentialNoticeStoreAPIKeyAndTheIdempotencyKeySecurelyBeforeSharingCheckoutURLNoEmailRecoveryIsAvailable GuestWalletTopupResponseCredentialNotice = "Store api_key and the Idempotency-Key securely before sharing checkout_url. No email recovery is available."
386: )
```

## G703 in cmd/reproducible-build/main.go:71

Explicit local CLI output paths. No remote path source or claimed confinement boundary.

Source SHA-256: `1ab18bc767ae2cdc5a96bf94aa3822ec58fd5b44e3bf7bab31647b83fd225487`
Severity: HIGH. Confidence: HIGH.
Finding: Path traversal via taint analysis

```go
70: 		}
71: 		if err := os.WriteFile(args[0], first, 0o644); err != nil {
72: 			return err
```

## G703 in cmd/reproducible-build/main.go:68

Explicit local CLI output paths. No remote path source or claimed confinement boundary.

Source SHA-256: `1ab18bc767ae2cdc5a96bf94aa3822ec58fd5b44e3bf7bab31647b83fd225487`
Severity: HIGH. Confidence: HIGH.
Finding: Path traversal via taint analysis

```go
67: 	if len(args) == 1 {
68: 		if err := os.MkdirAll(filepath.Dir(args[0]), 0o755); err != nil {
69: 			return err
```

## G703 in cmd/coverage-gain/main.go:58

Explicit local CLI output paths. No remote path source or claimed confinement boundary.

Source SHA-256: `62def279c8417dc1ba3c8e05cd2a05e5ff853ef1290e6852437c4fe1533c2baa`
Severity: HIGH. Confidence: HIGH.
Finding: Path traversal via taint analysis

```go
57: 	}
58: 	if err := os.WriteFile(filepath.Join(directory, "summary.json"), data, 0o600); err != nil {
59: 		return err
```

## G705 in cmd/reproducible-build/upload_test.go:36

Local upload test returns a JSON fixture to a CLI client. No browser rendering or HTML sink in the tested flow.

Source SHA-256: `03b01546690072902765e00cb498db6dc822589cd5d89bc891d9e4fc5e82150a`
Severity: MEDIUM. Confidence: HIGH.
Finding: XSS via taint analysis

```go
35: 					}
36: 					fmt.Fprintf(w, `{"url":"http://%s/upload?signed-fixture"}`, r.Host)
37: 					return
```

## G204 in cmd/reproducible-build/upload_test.go:47

Fixed executable and argument array. Build helpers consume local Git arguments; upload test invokes the fixed repository script. No shell interpolation of remote data.

Source SHA-256: `03b01546690072902765e00cb498db6dc822589cd5d89bc891d9e4fc5e82150a`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
46: 			defer server.Close()
47: 			command := exec.Command("bash", "-x", script)
48: 			command.Dir = directory
```

## G204 in cmd/reproducible-build/main_test.go:21

Fixed executable and argument array. Build helpers consume local Git arguments; upload test invokes the fixed repository script. No shell interpolation of remote data.

Source SHA-256: `b39ec9ad06af8abe5c33d26e19df7080b69fdeab5ca59d298a7f5d10c5ba38be`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
20: 		t.Helper()
21: 		data, err := exec.Command("git", args...).CombinedOutput()
22: 		if err != nil {
```

## G204 in cmd/reproducible-build/main.go:23

Fixed executable and argument array. Build helpers consume local Git arguments; upload test invokes the fixed repository script. No shell interpolation of remote data.

Source SHA-256: `1ab18bc767ae2cdc5a96bf94aa3822ec58fd5b44e3bf7bab31647b83fd225487`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
22: 	git := func(args ...string) ([]byte, error) {
23: 		command := exec.Command("git", args...)
24: 		command.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(directory, "index"), "TZ=UTC")
```

## G204 in cmd/coverage-gain/main.go:22

Fixed executable and argument array. Build helpers consume local Git arguments; upload test invokes the fixed repository script. No shell interpolation of remote data.

Source SHA-256: `62def279c8417dc1ba3c8e05cd2a05e5ff853ef1290e6852437c4fe1533c2baa`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
21: func git(args ...string) (string, error) {
22: 	command := exec.Command("git", args...)
23: 	command.Env = append(os.Environ(), "LC_ALL=C")
```

## G204 in cmd/coverage-gain/main_test.go:26

Fixed executable and argument array. Build helpers consume local Git arguments; upload test invokes the fixed repository script. No shell interpolation of remote data.

Source SHA-256: `0aafc65741292ff8e02f31138dd3a6c2dd63fa5f4e34eef7d7c66ec0e1a11370`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with a potential tainted input or cmd arguments

```go
25: 		t.Helper()
26: 		command := exec.Command("git", append([]string{"-c", "user.name=Coverage test", "-c", "user.email=coverage@example.test", "-c", "commit.gpgsign=false"}, args...)...)
27: 		if data, err := command.CombinedOutput(); err != nil {
```

## G304 in cmd/coverage-gain/main_test.go:84

Test reads its own summary artifact within a temporary directory.

Source SHA-256: `0aafc65741292ff8e02f31138dd3a6c2dd63fa5f4e34eef7d7c66ec0e1a11370`
Severity: MEDIUM. Confidence: HIGH.
Finding: Potential file inclusion via variable

```go
83: 	}
84: 	report, err := os.ReadFile(filepath.Join(directory, "summary.json"))
85: 	if err != nil || !strings.Contains(string(report), `"Covered": 1`) {
```

## G107 in internal/testutil/testutil.go:15

Test driver selects the server URL; no remote user supplies this URL. HTTP body leak separately reproduced and repaired.

Source SHA-256: `1ae5148653d265ee654248ed19503d781e5443a0d98386e78949501e669ba194`
Severity: MEDIUM. Confidence: MEDIUM.
Finding: Potential HTTP request made with variable url

```go
14: func CheckTestServer(t *testing.T, url string) bool {
15: 	if response, err := http.Get(url); err != nil {
16: 		const SKIP_MOCK_TESTS = "SKIP_MOCK_TESTS"
```

## G302 in cmd/reproducible-build/main_test.go:37

Executable-bit fixture intentionally verifies preservation of executable files in module archives.

Source SHA-256: `b39ec9ad06af8abe5c33d26e19df7080b69fdeab5ca59d298a7f5d10c5ba38be`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect file permissions to be 0600 or less

```go
36: 	}
37: 	if err := os.Chmod("executable", 0o755); err != nil {
38: 		t.Fatal(err)
```

## G301 in cmd/reproducible-build/main.go:68

Caller-selected directory for source archive. Archive intended for publication; no secret file permission boundary.

Source SHA-256: `1ab18bc767ae2cdc5a96bf94aa3822ec58fd5b44e3bf7bab31647b83fd225487`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect directory permissions to be 0750 or less

```go
67: 	if len(args) == 1 {
68: 		if err := os.MkdirAll(filepath.Dir(args[0]), 0o755); err != nil {
69: 			return err
```

## G306 in cmd/reproducible-build/upload_test.go:27

Source archive or public fixture contents. Temporary fixture directories use testing.TempDir isolation.

Source SHA-256: `03b01546690072902765e00cb498db6dc822589cd5d89bc891d9e4fc5e82150a`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
26: 			directory := t.TempDir()
27: 			if err := os.WriteFile(filepath.Join(directory, "fixture.go"), []byte("package fixture\n"), 0o644); err != nil {
28: 				t.Fatal(err)
```

## G306 in cmd/reproducible-build/main_test.go:29

Source archive or public fixture contents. Temporary fixture directories use testing.TempDir isolation.

Source SHA-256: `b39ec9ad06af8abe5c33d26e19df7080b69fdeab5ca59d298a7f5d10c5ba38be`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
28: 		t.Helper()
29: 		if err := os.WriteFile(name, []byte(value), 0o644); err != nil {
30: 			t.Fatal(err)
```

## G306 in cmd/reproducible-build/main.go:71

Source archive or public fixture contents. Temporary fixture directories use testing.TempDir isolation.

Source SHA-256: `1ab18bc767ae2cdc5a96bf94aa3822ec58fd5b44e3bf7bab31647b83fd225487`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
70: 		}
71: 		if err := os.WriteFile(args[0], first, 0o644); err != nil {
72: 			return err
```

## G103 in internal/apijson/decoder.go:603

Only call assigns node.Raw into the generated JSON.raw metadata field. The pointer comes from the addressable current Go reflect.Value, without pointer arithmetic or stored unsafe pointers. reflect.Set performs typed assignment. RawJSON model tests cover metadata preservation.

Source SHA-256: `fdffb7b3c66a4b30e15a404f43391da29cf5c41df8dafd8ebd275f870f0810c4`
Severity: LOW. Confidence: HIGH.
Finding: Use of unsafe calls should be audited

```go
602: func setUnexportedField(field reflect.Value, value any) {
603: 	reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Set(reflect.ValueOf(value))
604: }
```

## G104 in xuser.go:1245

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1244: func (u XUserGetVerifiedFollowersResponseUnion) AsXUserGetVerifiedFollowersResponseUserListCoverageResponse() (v XUserGetVerifiedFollowersResponseUserListCoverageResponse) {
1245: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1246: 	return
```

## G104 in xuser.go:1240

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1239: func (u XUserGetVerifiedFollowersResponseUnion) AsPaginatedUsers() (v shared.PaginatedUsers) {
1240: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1241: 	return
```

## G104 in xuser.go:1049

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1048: func (u XUserGetFollowingResponseUnion) AsXUserGetFollowingResponseUserListCoverageResponse() (v XUserGetFollowingResponseUserListCoverageResponse) {
1049: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1050: 	return
```

## G104 in xuser.go:1044

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1043: func (u XUserGetFollowingResponseUnion) AsPaginatedUsers() (v shared.PaginatedUsers) {
1044: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1045: 	return
```

## G104 in xuser.go:855

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
854: func (u XUserGetFollowersResponseUnion) AsXUserGetFollowersResponseUserListCoverageResponse() (v XUserGetFollowersResponseUserListCoverageResponse) {
855: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
856: 	return
```

## G104 in xuser.go:850

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `393711f443697a1d601d7954afdc807af7fce13994acea082f8589c4479b0ca8`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
849: func (u XUserGetFollowersResponseUnion) AsPaginatedUsers() (v shared.PaginatedUsers) {
850: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
851: 	return
```

## G104 in xtweet.go:3177

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `5ff99fa6a59cc04ae065566a25b8bdf180228ad19d1a369104a8c553c158d385`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3176: func (u XTweetSearchResponseUnion) AsXTweetSearchResponseTweetSearchCoverageResponse() (v XTweetSearchResponseTweetSearchCoverageResponse) {
3177: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3178: 	return
```

## G104 in xtweet.go:3172

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `5ff99fa6a59cc04ae065566a25b8bdf180228ad19d1a369104a8c553c158d385`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3171: func (u XTweetSearchResponseUnion) AsPaginatedTweets() (v shared.PaginatedTweets) {
3172: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3173: 	return
```

## G104 in xtweet.go:2107

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `5ff99fa6a59cc04ae065566a25b8bdf180228ad19d1a369104a8c553c158d385`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2106: func (u TweetDetailSportsContextScheduledAtMsUnion) AsString() (v string) {
2107: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2108: 	return
```

## G104 in xtweet.go:2102

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `5ff99fa6a59cc04ae065566a25b8bdf180228ad19d1a369104a8c553c158d385`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2101: func (u TweetDetailSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
2102: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2103: 	return
```

## G104 in xlist.go:352

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `25145de6f2111ee4920bd442320c7c6dd3591861062b317f010406895cafbeb1`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
351: func (u XListGetMembersResponseUnion) AsXListGetMembersResponseUserListCoverageResponse() (v XListGetMembersResponseUserListCoverageResponse) {
352: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
353: 	return
```

## G104 in xlist.go:347

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `25145de6f2111ee4920bd442320c7c6dd3591861062b317f010406895cafbeb1`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
346: func (u XListGetMembersResponseUnion) AsPaginatedUsers() (v shared.PaginatedUsers) {
347: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
348: 	return
```

## G104 in xlist.go:158

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `25145de6f2111ee4920bd442320c7c6dd3591861062b317f010406895cafbeb1`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
157: func (u XListGetFollowersResponseUnion) AsXListGetFollowersResponseUserListCoverageResponse() (v XListGetFollowersResponseUserListCoverageResponse) {
158: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
159: 	return
```

## G104 in xlist.go:153

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `25145de6f2111ee4920bd442320c7c6dd3591861062b317f010406895cafbeb1`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
152: func (u XListGetFollowersResponseUnion) AsPaginatedUsers() (v shared.PaginatedUsers) {
153: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
154: 	return
```

## G104 in xaccountconnectionattempt.go:158

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1aee8d8f5119ccf3bcae96b95eec4fc1abcd5c5f82dbfc7a745d52277c98e693`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
157: func (u XAccountConnectionAttemptGetResponseUnion) AsRequiresEmailCode() (v XAccountConnectionAttemptGetResponseRequiresEmailCode) {
158: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
159: 	return
```

## G104 in xaccountconnectionattempt.go:153

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1aee8d8f5119ccf3bcae96b95eec4fc1abcd5c5f82dbfc7a745d52277c98e693`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
152: func (u XAccountConnectionAttemptGetResponseUnion) AsFailed() (v XAccountConnectionAttemptGetResponseFailed) {
153: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
154: 	return
```

## G104 in xaccountconnectionattempt.go:148

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1aee8d8f5119ccf3bcae96b95eec4fc1abcd5c5f82dbfc7a745d52277c98e693`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
147: func (u XAccountConnectionAttemptGetResponseUnion) AsSuccess() (v XAccountConnectionAttemptGetResponseSuccess) {
148: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
149: 	return
```

## G104 in xaccountconnectionattempt.go:143

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1aee8d8f5119ccf3bcae96b95eec4fc1abcd5c5f82dbfc7a745d52277c98e693`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
142: func (u XAccountConnectionAttemptGetResponseUnion) AsPending() (v XAccountConnectionAttemptGetResponsePending) {
143: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
144: 	return
```

## G104 in xaccount.go:469

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
468: func (u XAccountReauthResponseUnion) AsXAccountReauthResponseXAccountConnectionChallenge() (v XAccountReauthResponseXAccountConnectionChallenge) {
469: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
470: 	return
```

## G104 in xaccount.go:464

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
463: func (u XAccountReauthResponseUnion) AsXAccountReauthResponseXAccountConnectionAttemptPending() (v XAccountReauthResponseXAccountConnectionAttemptPending) {
464: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
465: 	return
```

## G104 in xaccount.go:459

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
458: func (u XAccountReauthResponseUnion) AsXAccountReauthResponseSanitizedXAccount() (v XAccountReauthResponseSanitizedXAccount) {
459: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
460: 	return
```

## G104 in xaccount.go:264

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
263: func (u XAccountNewResponseUnion) AsXAccountNewResponseXAccountConnectionChallenge() (v XAccountNewResponseXAccountConnectionChallenge) {
264: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
265: 	return
```

## G104 in xaccount.go:259

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
258: func (u XAccountNewResponseUnion) AsXAccountNewResponseXAccountConnectionAttemptPending() (v XAccountNewResponseXAccountConnectionAttemptPending) {
259: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
260: 	return
```

## G104 in xaccount.go:254

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `1805341977562188617538ff4d7f5227277c7077b126a88d0d492795ba094e09`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
253: func (u XAccountNewResponseUnion) AsXAccountNewResponseSanitizedXAccount() (v XAccountNewResponseSanitizedXAccount) {
254: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
255: 	return
```

## G104 in supportattachment_test.go:19

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `021679a0e76e5072ec09e80829ddb94e792702aef786f737c9df98d020971c1a`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
18: 		w.WriteHeader(200)
19: 		w.Write([]byte("abc"))
20: 	}))
```

## G104 in shared/shared.go:25311

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
25310: func (u SearchTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
25311: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
25312: 	return
```

## G104 in shared/shared.go:25306

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
25305: func (u SearchTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
25306: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
25307: 	return
```

## G104 in shared/shared.go:23154

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
23153: func (u EmbeddedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
23154: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
23155: 	return
```

## G104 in shared/shared.go:23149

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
23148: func (u EmbeddedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
23149: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
23150: 	return
```

## G104 in shared/shared.go:22954

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22953: func (u EmbeddedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
22954: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22955: 	return
```

## G104 in shared/shared.go:22949

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22948: func (u EmbeddedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
22949: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22950: 	return
```

## G104 in shared/shared.go:22750

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22749: func (u EmbeddedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
22750: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22751: 	return
```

## G104 in shared/shared.go:22745

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22744: func (u EmbeddedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
22745: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22746: 	return
```

## G104 in shared/shared.go:22540

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22539: func (u EmbeddedTweetRetweetedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
22540: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22541: 	return
```

## G104 in shared/shared.go:22535

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22534: func (u EmbeddedTweetRetweetedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
22535: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
22536: 	return
```

## G104 in shared/shared.go:21001

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
21000: func (u EmbeddedTweetRetweetedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
21001: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
21002: 	return
```

## G104 in shared/shared.go:20996

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
20995: func (u EmbeddedTweetRetweetedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
20996: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
20997: 	return
```

## G104 in shared/shared.go:18215

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
18214: func (u EmbeddedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
18215: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
18216: 	return
```

## G104 in shared/shared.go:18210

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
18209: func (u EmbeddedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
18210: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
18211: 	return
```

## G104 in shared/shared.go:18005

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
18004: func (u EmbeddedTweetRetweetedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
18005: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
18006: 	return
```

## G104 in shared/shared.go:18000

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
17999: func (u EmbeddedTweetRetweetedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
18000: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
18001: 	return
```

## G104 in shared/shared.go:16470

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
16469: func (u EmbeddedTweetRetweetedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
16470: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
16471: 	return
```

## G104 in shared/shared.go:16465

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
16464: func (u EmbeddedTweetRetweetedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
16465: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
16466: 	return
```

## G104 in shared/shared.go:12501

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12500: func (u EmbeddedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
12501: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12502: 	return
```

## G104 in shared/shared.go:12496

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12495: func (u EmbeddedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
12496: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12497: 	return
```

## G104 in shared/shared.go:12297

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12296: func (u EmbeddedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
12297: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12298: 	return
```

## G104 in shared/shared.go:12292

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12291: func (u EmbeddedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
12292: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12293: 	return
```

## G104 in shared/shared.go:12087

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12086: func (u EmbeddedTweetQuotedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
12087: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12088: 	return
```

## G104 in shared/shared.go:12082

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
12081: func (u EmbeddedTweetQuotedTweetRetweetedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
12082: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
12083: 	return
```

## G104 in shared/shared.go:10552

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
10551: func (u EmbeddedTweetQuotedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
10552: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
10553: 	return
```

## G104 in shared/shared.go:10547

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
10546: func (u EmbeddedTweetQuotedTweetRetweetedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
10547: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
10548: 	return
```

## G104 in shared/shared.go:7780

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
7779: func (u EmbeddedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
7780: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
7781: 	return
```

## G104 in shared/shared.go:7775

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
7774: func (u EmbeddedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
7775: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
7776: 	return
```

## G104 in shared/shared.go:7570

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
7569: func (u EmbeddedTweetQuotedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
7570: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
7571: 	return
```

## G104 in shared/shared.go:7565

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
7564: func (u EmbeddedTweetQuotedTweetQuotedTweetRetweetedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
7565: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
7566: 	return
```

## G104 in shared/shared.go:6041

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
6040: func (u EmbeddedTweetQuotedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsString() (v string) {
6041: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
6042: 	return
```

## G104 in shared/shared.go:6036

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
6035: func (u EmbeddedTweetQuotedTweetQuotedTweetQuotedTweetSportsContextScheduledAtMsUnion) AsFloat() (v float64) {
6036: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
6037: 	return
```

## G104 in option/requestoption_test.go:166

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `1f0ee1564dbcadb14eeba9f20df17a7bb91a1a3528c1a57fb9cae41eb1ac9e1f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
165: 		}
166: 		wantURL, _ := url.Parse("https://xquik.com/api/v1/")
167: 		if cfg.DefaultBaseURL.String() != wantURL.String() {
```

## G104 in mock_server_test.go:18

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `5bf8e9afeadda478b4c80c8119e6bfb366d9eb82f25a9c39e1bd38f5347b13f3`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
17: 		writer.Header().Set("Content-Type", "application/json")
18: 		_, _ = writer.Write([]byte("{}"))
19: 	}))
```

## G104 in internal/requestconfig/requestconfig_test.go:485

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
484:
485: 	cfg.DefaultBaseURL, _ = url.Parse("https://example.com/")
486: 	wantErr := errors.New("transport failed")
```

## G104 in internal/requestconfig/requestconfig_test.go:453

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
452: 	cfg := testConfig(t, http.MethodPost, "/resource", reader, &dst)
453: 	cfg.BaseURL, _ = url.Parse(server.URL + "/")
454: 	cfg.MaxRetries = 1
```

## G104 in internal/requestconfig/requestconfig_test.go:443

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
442: 		w.Header().Set("Content-Type", "application/json")
443: 		_, _ = io.WriteString(w, "{}")
444: 	}))
```

## G104 in internal/requestconfig/requestconfig_test.go:409

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
408: 		cfg := testConfig(t, http.MethodGet, "/resource", nil, &dst)
409: 		cfg.BaseURL, _ = url.Parse("https://example.com/")
410: 		cfg.MaxRetries = 0
```

## G104 in internal/requestconfig/requestconfig_test.go:399

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
398: 			w.WriteHeader(http.StatusBadRequest)
399: 			_, _ = io.WriteString(w, "{")
400: 		}, http.MethodGet, nil, nil)
```

## G104 in internal/requestconfig/requestconfig_test.go:385

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
384: 			w.WriteHeader(http.StatusBadRequest)
385: 			_, _ = io.WriteString(w, `{"message":"bad request"}`)
386: 		}, http.MethodGet, nil, nil)
```

## G104 in internal/requestconfig/requestconfig_test.go:369

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
368: 		cfg := testConfig(t, http.MethodGet, "/resource", nil, &responseBody)
369: 		cfg.BaseURL, _ = url.Parse(server.URL + "/")
370: 		cfg.MaxRetries = 0
```

## G104 in internal/requestconfig/requestconfig_test.go:342

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
341: 				w.Header().Set("Content-Type", test.contentType)
342: 				_, _ = io.WriteString(w, test.body)
343: 			}, http.MethodGet, nil, test.dst)
```

## G104 in internal/requestconfig/requestconfig_test.go:100

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `d2545851e7d1e0b42e7f82d74c71a2c4378fa1f968769eff40592137be9a7a20`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
99: 	cfg := testConfig(t, method, "/resource", body, dst)
100: 	cfg.BaseURL, _ = url.Parse(server.URL + "/")
101: 	cfg.MaxRetries = 0
```

## G104 in internal/requestconfig/requestconfig.go:492

Media type classification intentionally ignores parameter parse errors. A valid media type remains usable when parameters fail; invalid types fall through to typed plaintext handling rather than accepting arbitrary structured data.

Source SHA-256: `da21a66edc55f28a73f5b209e97f83a6e35bac386c2a37cc7f3ffdb4c2119166`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
491: 	contentType := res.Header.Get("content-type")
492: 	mediaType, _, _ := mime.ParseMediaType(contentType)
493: 	isJSON := strings.Contains(mediaType, "application/json") || strings.HasSuffix(mediaType, "+json")
```

## G104 in internal/requestconfig/requestconfig.go:486

Response cleanup after read or before retry. Read/request errors are handled separately; cleanup error does not replace the primary request result. Close is still invoked, and raw-response ownership is transferred explicitly elsewhere.

Source SHA-256: `da21a66edc55f28a73f5b209e97f83a6e35bac386c2a37cc7f3ffdb4c2119166`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
485: 	contents, err := io.ReadAll(res.Body)
486: 	_ = res.Body.Close()
487: 	if err != nil {
```

## G104 in internal/requestconfig/requestconfig.go:461

Response cleanup after read or before retry. Read/request errors are handled separately; cleanup error does not replace the primary request result. Close is still invoked, and raw-response ownership is transferred explicitly elsewhere.

Source SHA-256: `da21a66edc55f28a73f5b209e97f83a6e35bac386c2a37cc7f3ffdb4c2119166`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
460: 		contents, err := io.ReadAll(res.Body)
461: 		_ = res.Body.Close()
462: 		if err != nil {
```

## G104 in internal/requestconfig/requestconfig.go:438

Response cleanup after read or before retry. Read/request errors are handled separately; cleanup error does not replace the primary request result. Close is still invoked, and raw-response ownership is transferred explicitly elsewhere.

Source SHA-256: `da21a66edc55f28a73f5b209e97f83a6e35bac386c2a37cc7f3ffdb4c2119166`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
437: 		if res != nil && res.Body != nil {
438: 			_ = res.Body.Close()
439: 		}
```

## G104 in internal/requestconfig/helpers_test.go:229

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `f372ebd46b342159af8dae468782aae0a565da7fa7cd592d122ceb4e6dd3bc21`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
228: func TestMiddlewareAndExecuteNewRequest(t *testing.T) {
229: 	req, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
230: 	called := false
```

## G104 in internal/requestconfig/helpers_test.go:168

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `f372ebd46b342159af8dae468782aae0a565da7fa7cd592d122ceb4e6dd3bc21`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
167: func TestSecurityOptions(t *testing.T) {
168: 	req, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
169: 	cfg := &RequestConfig{Request: req, APIKey: "key", BearerToken: "token"}
```

## G104 in internal/requestconfig/helpers_test.go:130

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `f372ebd46b342159af8dae468782aae0a565da7fa7cd592d122ceb4e6dd3bc21`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
129: 	cfg := testConfig(t, http.MethodPost, "/resource", bytes.NewBufferString("body"), nil)
130: 	cfg.BaseURL, _ = url.Parse(server.URL + "/")
131: 	if err := cfg.Execute(); err != nil {
```

## G104 in internal/requestconfig/helpers_test.go:20

Literal valid method/URL or httptest-generated local URL. No untrusted input; the resulting request/URL is used by assertions.

Source SHA-256: `f372ebd46b342159af8dae468782aae0a565da7fa7cd592d122ceb4e6dd3bc21`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
19: func TestRetryHelpers(t *testing.T) {
20: 	req, _ := http.NewRequest(http.MethodPost, "https://example.com", strings.NewReader("body"))
21: 	req.GetBody = nil
```

## G104 in internal/encoding/json/stream_upstream_test.go:499

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `0d17a7dc6e3c583874aa5ae50cc43774ca410d6a329dc3a03fc94dda9cca0e88`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
498: 	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
499: 		w.Write([]byte(raw))
500: 	}))
```

## G104 in internal/encoding/json/stream_upstream_test.go:381

io.Pipe reader/writer cleanup in the test; pipe Close implementations return nil. Reads and output behavior are asserted separately.

Source SHA-256: `0d17a7dc6e3c583874aa5ae50cc43774ca410d6a329dc3a03fc94dda9cca0e88`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
380: 			r.Close()
381: 			w.Close()
382: 		})
```

## G104 in internal/encoding/json/stream_upstream_test.go:380

io.Pipe reader/writer cleanup in the test; pipe Close implementations return nil. Reads and output behavior are asserted separately.

Source SHA-256: `0d17a7dc6e3c583874aa5ae50cc43774ca410d6a329dc3a03fc94dda9cca0e88`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
379: 			}
380: 			r.Close()
381: 			w.Close()
```

## G104 in internal/encoding/json/encode_upstream_test.go:1333

Panic regression: deferred recover assertion or following failure statement rejects ordinary return. An error result is not the asserted behavior.

Source SHA-256: `a2a8b7e67da52b2e0998ec1bfa1bb47652c29639632599b4332432ece3b90ba7`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1332: 	}()
1333: 	Marshal(&marshalPanic{})
1334: 	t.Error("Marshal should have panicked")
```

## G104 in internal/encoding/json/decode_upstream_test.go:2637

Panic regression: deferred recover assertion or following failure statement rejects ordinary return. An error result is not the asserted behavior.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2636: 	}()
2637: 	Unmarshal([]byte("{}"), &unmarshalPanic{})
2638: 	t.Fatalf("Unmarshal should have panicked")
```

## G104 in internal/encoding/json/decode_upstream_test.go:1368

Best-effort diagnostic serialization inside a branch that already fails the test. Errors cannot turn the test green.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1367: 				gotJSON, _ := Marshal(got)
1368: 				wantJSON, _ := Marshal(tt.out)
1369: 				t.Fatalf("%s: Decode:\n\tgot:  %#+v\n\twant: %#+v\n\n\tgotJSON:  %s\n\twantJSON: %s", tt.Where, got, tt.out, gotJSON, wantJSON)
```

## G104 in internal/encoding/json/decode_upstream_test.go:1367

Best-effort diagnostic serialization inside a branch that already fails the test. Errors cannot turn the test green.

Source SHA-256: `c9e5bf874a2aa1daf49b0ff1253ba34d4c0f77099dc6ef733e271f9117cf565c`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1366: 			if got := v.Elem().Interface(); !reflect.DeepEqual(got, tt.out) {
1367: 				gotJSON, _ := Marshal(got)
1368: 				wantJSON, _ := Marshal(tt.out)
```

## G104 in internal/apiquery/query_test.go:411

Unescapes the output of url.Values.Encode, which produces valid escapes.

Source SHA-256: `22ae7514cbfbaff006034add312edb0d3f6ba3201384885ea958d6eb0af34d2b`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
410: 			}
411: 			str, _ := url.QueryUnescape(values.Encode())
412: 			if str != test.enc {
```

## G104 in internal/apiquery/coverage_test.go:107-110

Panic regression: deferred recover assertion or following failure statement rejects ordinary return. An error result is not the asserted behavior.

Source SHA-256: `0ae56f6c4de93b85d28b32a32e6f1c373d885420718b080a5dfceed4778b67a0`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
106: 			}()
107: 			_, _ = MarshalWithSettings(
108: 				[]string{"tweet"},
109: 				QuerySettings{ArrayFormat: format},
110: 			)
111: 		})
```

## G104 in internal/apijson/decoder.go:421

Lenient anonymous/nullable field decoding. Null optional unmarshalling has an unconditional nil-error path. Object field decoding records metadata and preserves raw JSON; it is not an authorization validator.

Source SHA-256: `fdffb7b3c66a4b30e15a404f43391da29cf5c41df8dafd8ebd275f870f0810c4`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
420: 			if itemNode.Type == gjson.Null && dest.IsValid() && dest.Type().Implements(reflect.TypeOf((*param.Optional)(nil)).Elem()) {
421: 				_ = dest.Addr().Interface().(json.Unmarshaler).UnmarshalJSON([]byte(itemNode.Raw))
422: 				continue
```

## G104 in internal/apijson/decoder.go:354

Lenient anonymous/nullable field decoding. Null optional unmarshalling has an unconditional nil-error path. Object field decoding records metadata and preserves raw JSON; it is not an authorization validator.

Source SHA-256: `fdffb7b3c66a4b30e15a404f43391da29cf5c41df8dafd8ebd275f870f0810c4`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
353: 		for _, decoder := range anonymousDecoders {
354: 			_ = decoder.fn(node, value.FieldByIndex(decoder.idx), state)
355: 		}
```

## G104 in internal/apierror/apierror.go:133

Best-effort byte-only diagnostic API. Dump errors produce no dump; no request is sent as an operation. Credentials are redacted on copies before dump. Request/response redaction regression suite covers original immutability.

Source SHA-256: `bb042470985ac7c11511fe78065683a44ec66e7c9bbd2ff127b7dad8f27e59a9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
132: 	}
133: 	out, _ := httputil.DumpResponse(&responseCopy, body)
134: 	return out
```

## G104 in internal/apierror/apierror.go:120

Best-effort byte-only diagnostic API. Dump errors produce no dump; no request is sent as an operation. Credentials are redacted on copies before dump. Request/response redaction regression suite covers original immutability.

Source SHA-256: `bb042470985ac7c11511fe78065683a44ec66e7c9bbd2ff127b7dad8f27e59a9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
119: 	}
120: 	out, _ := httputil.DumpRequestOut(&requestCopy, body)
121: 	return out
```

## G104 in extraction_test.go:242

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `dd6d585c59521d09ebe7bc70e23219d27a86e0f625e96b3e4bbba399e0b35b9a`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
241: 		w.WriteHeader(200)
242: 		w.Write([]byte("abc"))
243: 	}))
```

## G104 in draw_test.go:74

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `650c945d3a368ef560b4f21fe634f77a0c1137be2f423dd57aa787f0e7459ada`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
73: 		w.WriteHeader(200)
74: 		w.Write([]byte("abc"))
75: 	}))
```

## G104 in compose.go:154

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `dce80969fdf0db1947472d7e4b644c67d46b73c09bf6c63333ccb652bd64ab89`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
153: func (u ComposeNewResponseUnion) AsComposeNewResponseComposeGenerationResult() (v ComposeNewResponseComposeGenerationResult) {
154: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
155: 	return
```

## G104 in compose.go:149

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `dce80969fdf0db1947472d7e4b644c67d46b73c09bf6c63333ccb652bd64ab89`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
148: func (u ComposeNewResponseUnion) AsComposeNewResponseComposeWritingResult() (v ComposeNewResponseComposeWritingResult) {
149: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
150: 	return
```

## G104 in compose.go:144

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `dce80969fdf0db1947472d7e4b644c67d46b73c09bf6c63333ccb652bd64ab89`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
143: func (u ComposeNewResponseUnion) AsComposeNewResponseComposeScoreResult() (v ComposeNewResponseComposeScoreResult) {
144: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
145: 	return
```

## G104 in compose.go:139

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `dce80969fdf0db1947472d7e4b644c67d46b73c09bf6c63333ccb652bd64ab89`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
138: func (u ComposeNewResponseUnion) AsComposeNewResponseComposeRefineResult() (v ComposeNewResponseComposeRefineResult) {
139: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
140: 	return
```

## G104 in compose.go:134

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `dce80969fdf0db1947472d7e4b644c67d46b73c09bf6c63333ccb652bd64ab89`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
133: func (u ComposeNewResponseUnion) AsComposeNewResponseComposePrepareResult() (v ComposeNewResponseComposePrepareResult) {
134: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
135: 	return
```

## G104 in client_test.go:48

This test asserts the observed User-Agent header. Endpoint-result correctness is covered separately; transport error is not the subject of this metadata assertion.

Source SHA-256: `e4026f258d8ec5d5e98f4b21028367c2da0bc31ebc97da9aa185d3fae8ffc445`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
47: 	)
48: 	_, _ = client.Account.Get(context.Background())
49: 	if userAgent != fmt.Sprintf("XTwitterScraper/Go %s", internal.PackageVersion) {
```

## G104 in client_convenience_test.go:23

Local test HTTP handler writes fixture output. Client-side response/result assertions cover delivered bytes; this call is not a production sink.

Source SHA-256: `b8c9511695deb46a3938509702c511400e3602b67ebcad22cadce3de9a24dc2c`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
22: 		w.Header().Set("Content-Type", "application/json")
23: 		_, _ = io.WriteString(w, "{}")
24: 	}))
```

## G204 in internal/scripttest/release_local_test.go:145

Test-only Git helper. The tests pass literal Git arguments, and the command runs in a temporary repository that the test created. No input comes from outside the test.

Source SHA-256: `6d1b837c6711591788603f40fad3d2e89637d2c2b1164f4a5e7e0c93110a62a1`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
144: 	fixture.t.Helper()
145: 	command := exec.Command("git", args...)
146: 	command.Dir, command.Env = directory, fixture.env
```

## G204 in internal/scripttest/dependency_audit_test.go:110

Test-only runner for scripts/dependency-audit. The script path is this repository's file, and root is the test's temporary folder. A fake go command and fixed report files stand in for every outside system.

Source SHA-256: `a85797b83720f65194afcb3f705f182c8a4bc46c0181fe82200bf5ee3aea7335`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
109: 	write("audit-exceptions.json", encode(exceptions), 0o644)
110: 	command := exec.Command(script, root)
111: 	command.Env = append(os.Environ(),
```

## G204 in internal/scripttest/codeql_security_test.go:56

Test-only runner for scripts/codeql-security. The script path is this repository's file, and a fake CodeQL command that the test wrote stands in for the real CLI.

Source SHA-256: `4c73b90ed74b421841316dbdb176fe063f2543ba74e80bc91ac0bbca9732ee2e`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with variable

```go
55: 	}
56: 	command := exec.Command(script)
57: 	command.Env = append(os.Environ(), "XQUIK_CODEQL_BIN="+codeql, "FAKE_REPORT="+reportPath, "TMPDIR="+root)
```

## G204 in internal/scripttest/release_local_test.go:156

Test-only runner for bin/release-local. The path points at the copy in the test's temporary repository, and the arguments are literal flags from each test case. Fake gh and curl commands stand in for GitHub and the module proxy.

Source SHA-256: `6d1b837c6711591788603f40fad3d2e89637d2c2b1164f4a5e7e0c93110a62a1`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with a potential tainted input or cmd arguments

```go
155: 	fixture.t.Helper()
156: 	command := exec.Command(filepath.Join(fixture.repo, "bin", "release-local"), args...)
157: 	command.Dir, command.Env = fixture.t.TempDir(), fixture.env
```

## G306 in internal/scripttest/codeql_security_test.go:50

Test-only stand-in for the CodeQL CLI, written into the test's temporary folder. It must be executable, so it needs mode 0o755. Its content is a literal in the test.

Source SHA-256: `4c73b90ed74b421841316dbdb176fe063f2543ba74e80bc91ac0bbca9732ee2e`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
49: 	reportPath := filepath.Join(root, "report.sarif")
50: 	if err := os.WriteFile(codeql, []byte(fakeCodeQL), 0o755); err != nil {
51: 		t.Fatal(err)
```

## G104 in shared/shared.go:791

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
790: func (u CommunityMembersFacepileUnion) AsCommunityMembersFacepileCommunityMemberPreview() (v CommunityMembersFacepileCommunityMemberPreview) {
791: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
792: 	return
```

## G104 in shared/shared.go:786

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
785: func (u CommunityMembersFacepileUnion) AsUserProfile() (v UserProfile) {
786: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
787: 	return
```

## G104 in shared/shared.go:507

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
506: func (u CommunityCreatorUnion) AsCommunityCreatorObject() (v CommunityCreatorObject) {
507: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
508: 	return
```

## G104 in shared/shared.go:502

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `763dbe72ed59eed53d26c89c96ce0460e9e41d6be4b73d30fcb8c7731b77a62f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
501: func (u CommunityCreatorUnion) AsUserProfile() (v UserProfile) {
502: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
503: 	return
```

## G104 in xanalysis.go:4143

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
4142: func (u XAnalysisViralScoreResponseResultAnswersUnion) AsString() (v string) {
4143: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
4144: 	return
```

## G104 in xanalysis.go:4138

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
4137: func (u XAnalysisViralScoreResponseResultAnswersUnion) AsFloat() (v float64) {
4138: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
4139: 	return
```

## G104 in xanalysis.go:4000

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3999: func (u XAnalysisViralScoreResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
4000: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
4001: 	return
```

## G104 in xanalysis.go:3995

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3994: func (u XAnalysisViralScoreResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
3995: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3996: 	return
```

## G104 in xanalysis.go:3447

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3446: func (u XAnalysisSentimentResponseResultAnswersUnion) AsString() (v string) {
3447: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3448: 	return
```

## G104 in xanalysis.go:3442

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3441: func (u XAnalysisSentimentResponseResultAnswersUnion) AsFloat() (v float64) {
3442: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3443: 	return
```

## G104 in xanalysis.go:3306

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3305: func (u XAnalysisSentimentResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
3306: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3307: 	return
```

## G104 in xanalysis.go:3301

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
3300: func (u XAnalysisSentimentResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
3301: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
3302: 	return
```

## G104 in xanalysis.go:2753

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2752: func (u XAnalysisNewsResponseResultAnswersUnion) AsString() (v string) {
2753: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2754: 	return
```

## G104 in xanalysis.go:2748

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2747: func (u XAnalysisNewsResponseResultAnswersUnion) AsFloat() (v float64) {
2748: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2749: 	return
```

## G104 in xanalysis.go:2614

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2613: func (u XAnalysisNewsResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
2614: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2615: 	return
```

## G104 in xanalysis.go:2609

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2608: func (u XAnalysisNewsResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
2609: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2610: 	return
```

## G104 in xanalysis.go:2063

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2062: func (u XAnalysisMarketSignalsResponseResultAnswersUnion) AsString() (v string) {
2063: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2064: 	return
```

## G104 in xanalysis.go:2058

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
2057: func (u XAnalysisMarketSignalsResponseResultAnswersUnion) AsFloat() (v float64) {
2058: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
2059: 	return
```

## G104 in xanalysis.go:1920

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1919: func (u XAnalysisMarketSignalsResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
1920: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1921: 	return
```

## G104 in xanalysis.go:1915

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1914: func (u XAnalysisMarketSignalsResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
1915: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1916: 	return
```

## G104 in xanalysis.go:1363

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1362: func (u XAnalysisClassifyResponseResultAnswersUnion) AsString() (v string) {
1363: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1364: 	return
```

## G104 in xanalysis.go:1358

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1357: func (u XAnalysisClassifyResponseResultAnswersUnion) AsFloat() (v float64) {
1358: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1359: 	return
```

## G104 in xanalysis.go:1222

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1221: func (u XAnalysisClassifyResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
1222: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1223: 	return
```

## G104 in xanalysis.go:1217

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
1216: func (u XAnalysisClassifyResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
1217: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
1218: 	return
```

## G104 in xanalysis.go:669

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
668: func (u XAnalysisBrandResponseResultAnswersUnion) AsString() (v string) {
669: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
670: 	return
```

## G104 in xanalysis.go:664

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
663: func (u XAnalysisBrandResponseResultAnswersUnion) AsFloat() (v float64) {
664: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
665: 	return
```

## G104 in xanalysis.go:530

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
529: func (u XAnalysisBrandResponseResultAnalysisAnswerValueUnion) AsString() (v string) {
530: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
531: 	return
```

## G104 in xanalysis.go:525

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `f81db98257a5a842b93806fdf76f9c6f7903a9c2ae146647356e2d465575b11f`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
524: func (u XAnalysisBrandResponseResultAnalysisAnswerValueUnion) AsFloat() (v float64) {
525: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
526: 	return
```

## G304 in internal/apicheck/apicheck.go:118

The API coverage and field checks read the spec file that the developer running bin/check-local names in XQUIK_OPENAPI_SPEC. No remote caller supplies the path, and the checks only parse the file as JSON.

Source SHA-256: `20e2b4585c3a6d6c4a6c0dcb8a2d8659930f1185c4530071d696d73d294cc0e4`
Severity: MEDIUM. Confidence: HIGH.
Finding: Potential file inclusion via variable

```go
117: 	if !strings.HasPrefix(source, "https://") && !strings.HasPrefix(source, "http://") {
118: 		return os.ReadFile(source)
119: 	}
```

## G204 in internal/scripttest/temp_cleanup_test.go:264

Test-only runner for the check scripts and bin/release-local. The paths point at this repository's scripts or the copy in the test's temporary repository, and the arguments are literal flags from each test case. Fake tools stand in for go, CodeQL, uv, gh and curl.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with a potential tainted input or cmd arguments

```go
263: 	}
264: 	cmd := exec.Command(filepath.Join(fixture.repo, "bin", "release-local"), args...)
265: 	cmd.Dir = t.TempDir()
```

## G204 in internal/scripttest/temp_cleanup_test.go:123

Test-only runner for the check scripts and bin/release-local. The paths point at this repository's scripts or the copy in the test's temporary repository, and the arguments are literal flags from each test case. Fake tools stand in for go, CodeQL, uv, gh and curl.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Subprocess launched with a potential tainted input or cmd arguments

```go
122: 	}
123: 	cmd := exec.Command(command[0], command[1:]...)
124: 	cmd.Env = append(os.Environ(), env...)
```

## G306 in internal/scripttest/temp_cleanup_test.go:254

Test-only stand-in for bin/check-local, written into the test's temporary repository. It must be executable, so it needs mode 0o755. Each test supplies its content.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
253: 	checkLocal = "#!/bin/sh\nmktemp \"${GOTMPDIR:-$TMPDIR}/go-build.XXXXXX\" >/dev/null || exit 1\n" + checkLocal
254: 	if err := os.WriteFile(filepath.Join(fixture.repo, "bin", "check-local"), []byte(checkLocal), 0o755); err != nil {
255: 		t.Fatal(err)
```

## G306 in internal/scripttest/temp_cleanup_test.go:105

Test-only stand-ins for the check tools, written into the test's temporary folder. They must be executable, so they need mode 0o755. Their content is a literal in the test.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect WriteFile permissions to be 0600 or less

```go
104: 	for _, tool := range test.tools {
105: 		if err := os.WriteFile(filepath.Join(bin, tool), []byte(fakeTool), 0o755); err != nil {
106: 			t.Fatal(err)
```

## G302 in internal/scripttest/temp_cleanup_test.go:130

Test-only cleanup restores owner access to directories in the fake module cache. The cache is inside the test's temporary root. Mode 0o700 lets the test remove its read-only fixture and grants no access to other users.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Expect file permissions to be 0600 or less

```go
129: 		for _, directory := range []string{moduleCache, filepath.Join(moduleCache, "cache"), filepath.Join(moduleCache, "cache", "download")} {
130: 			if err := os.Chmod(directory, 0o700); err != nil && !errors.Is(err, os.ErrNotExist) {
131: 				t.Errorf("%v\n%s\n%s", err, cmd.Stdout, cmd.Stderr)
```

## G304 in internal/scripttest/temp_cleanup_test.go:327

Test-only read of retained coverage artifacts. The output directory comes from t.TempDir and the file names are the literal coverage.out and coverage.xml cases. No external input supplies either path.

Source SHA-256: `e56c4cae1eda5a921d1f2ae82671c4168844fe2d5741193c50433b902ff0db92`
Severity: MEDIUM. Confidence: HIGH.
Finding: Potential file inclusion via variable

```go
326: 				for _, name := range []string{"coverage.out", "coverage.xml"} {
327: 					data, err := os.ReadFile(filepath.Join(output, name))
328: 					if err != nil || string(data) != "mode: set\n" {
```

## G104 in activity.go:145

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `e5dd55cc198ef4d5cf374d71265f30d7b971526cd7785f390f7363e7275775e9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
144: func (u ActivityLogRowResultsUnion) AsInt() (v int64) {
145: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
146: 	return
```

## G104 in activity.go:150

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `e5dd55cc198ef4d5cf374d71265f30d7b971526cd7785f390f7363e7275775e9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
149: func (u ActivityLogRowResultsUnion) AsString() (v string) {
150: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
151: 	return
```

## G104 in activity.go:180

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `e5dd55cc198ef4d5cf374d71265f30d7b971526cd7785f390f7363e7275775e9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
179: func (u ActivityLogRowCreditsUnion) AsInt() (v int64) {
180: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
181: 	return
```

## G104 in activity.go:185

Generated best-effort As variant conversion, signature returns a value without an error channel. README response union contract and numeric/string/connection variant regressions preserve this behavior. Successful network JSON responses are parsed by encoding/json decoder before model conversion.

Source SHA-256: `e5dd55cc198ef4d5cf374d71265f30d7b971526cd7785f390f7363e7275775e9`
Severity: LOW. Confidence: HIGH.
Finding: Errors unhandled

```go
184: func (u ActivityLogRowCreditsUnion) AsString() (v string) {
185: 	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
186: 	return
```
