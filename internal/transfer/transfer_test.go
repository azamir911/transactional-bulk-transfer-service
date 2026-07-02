package transfer

import (
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func TestBuildCommand_ValidRequests(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		req           BulkRequest
		wantTotal     int64
		wantTransfers int
	}{
		{
			name:          "minimal",
			req:           minimalRequest(),
			wantTotal:     123,
			wantTransfers: 1,
		},
		{
			name:          "sample1",
			req:           loadRequest(t, "../../assets/sample1.json"),
			wantTotal:     6225150,
			wantTransfers: 3,
		},
		{
			name:          "sample2",
			req:           loadRequest(t, "../../assets/sample2.json"),
			wantTotal:     10648216,
			wantTransfers: 4,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := BuildCommand(tc.req)
			if err != nil {
				t.Fatalf("BuildCommand returned error: %v", err)
			}

			if got.OrganizationBIC != tc.req.OrganizationBIC {
				t.Fatalf("OrganizationBIC=%q, want %q", got.OrganizationBIC, tc.req.OrganizationBIC)
			}
			if got.OrganizationIBAN != tc.req.OrganizationIBAN {
				t.Fatalf("OrganizationIBAN=%q, want %q", got.OrganizationIBAN, tc.req.OrganizationIBAN)
			}
			if got.TotalCents != tc.wantTotal {
				t.Fatalf("TotalCents=%d, want %d", got.TotalCents, tc.wantTotal)
			}
			if len(got.Transfers) != tc.wantTransfers {
				t.Fatalf("len(Transfers)=%d, want %d", len(got.Transfers), tc.wantTransfers)
			}
		})
	}
}

func TestBuildCommand_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  BulkRequest
		want []fieldCode
	}{
		{
			name: "missing_organization_iban",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.OrganizationIBAN = " "
			}),
			want: []fieldCode{{field: "organization_iban", code: "required"}},
		},
		{
			name: "missing_organization_bic",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.OrganizationBIC = ""
			}),
			want: []fieldCode{{field: "organization_bic", code: "required"}},
		},
		{
			name: "empty_credit_transfers",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.CreditTransfers = []CreditTransferRequest{}
			}),
			want: []fieldCode{{field: "credit_transfers", code: "required"}},
		},
		{
			name: "invalid_amount_format",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.CreditTransfers[0].Amount = "1.234"
			}),
			want: []fieldCode{{field: "credit_transfers[0].amount", code: "invalid_amount"}},
		},
		{
			name: "zero_amount",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.CreditTransfers[0].Amount = "0.00"
			}),
			want: []fieldCode{{field: "credit_transfers[0].amount", code: "invalid_amount"}},
		},
		{
			name: "invalid_currency",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.CreditTransfers[0].Currency = "USD"
			}),
			want: []fieldCode{{field: "credit_transfers[0].currency", code: "invalid_currency"}},
		},
		{
			name: "missing_required_transfer_fields",
			req: mutateRequest(minimalRequest(), func(req *BulkRequest) {
				req.CreditTransfers[0] = CreditTransferRequest{}
			}),
			want: []fieldCode{
				{field: "credit_transfers[0].amount", code: "required"},
				{field: "credit_transfers[0].currency", code: "required"},
				{field: "credit_transfers[0].counterparty_bic", code: "required"},
				{field: "credit_transfers[0].counterparty_iban", code: "required"},
				{field: "credit_transfers[0].counterparty_name", code: "required"},
				{field: "credit_transfers[0].description", code: "required"},
			},
		},
		{
			name: "sum_overflow",
			req: BulkRequest{
				OrganizationBIC:  "OIVUSCLQXXX",
				OrganizationIBAN: "FR10474608000002006107XXXXX",
				CreditTransfers: []CreditTransferRequest{
					validTransfer("92233720368547758.07"),
					validTransfer("0.01"),
				},
			},
			want: []fieldCode{{field: "credit_transfers", code: "overflow"}},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := BuildCommand(tc.req)
			if err == nil {
				t.Fatal("BuildCommand expected validation error, got nil")
			}
			assertFieldCodes(t, err, tc.want)
		})
	}
}

func TestBuildCommand_TrimsTextFields(t *testing.T) {
	t.Parallel()

	req := BulkRequest{
		OrganizationBIC:  " OIVUSCLQXXX ",
		OrganizationIBAN: "\tFR10474608000002006107XXXXX\n",
		CreditTransfers: []CreditTransferRequest{{
			Amount:           "1.23",
			Currency:         "EUR",
			CounterpartyBIC:  " CRLYFRPPTOU ",
			CounterpartyIBAN: " EE383680981021245685 ",
			CounterpartyName: " Bip Bip ",
			Description:      " Wonderland/4410 ",
		}},
	}

	got, err := BuildCommand(req)
	if err != nil {
		t.Fatalf("BuildCommand returned error: %v", err)
	}

	if got.OrganizationBIC != "OIVUSCLQXXX" {
		t.Fatalf("OrganizationBIC=%q", got.OrganizationBIC)
	}
	if got.OrganizationIBAN != "FR10474608000002006107XXXXX" {
		t.Fatalf("OrganizationIBAN=%q", got.OrganizationIBAN)
	}
	if got.Transfers[0].CounterpartyBIC != "CRLYFRPPTOU" {
		t.Fatalf("CounterpartyBIC=%q", got.Transfers[0].CounterpartyBIC)
	}
	if got.Transfers[0].CounterpartyIBAN != "EE383680981021245685" {
		t.Fatalf("CounterpartyIBAN=%q", got.Transfers[0].CounterpartyIBAN)
	}
	if got.Transfers[0].CounterpartyName != "Bip Bip" {
		t.Fatalf("CounterpartyName=%q", got.Transfers[0].CounterpartyName)
	}
	if got.Transfers[0].Description != "Wonderland/4410" {
		t.Fatalf("Description=%q", got.Transfers[0].Description)
	}
}

func TestBuildCommand_PreservesTransferOrder(t *testing.T) {
	t.Parallel()

	got, err := BuildCommand(twoTransferRequest())
	if err != nil {
		t.Fatalf("BuildCommand returned error: %v", err)
	}

	if len(got.Transfers) != 2 {
		t.Fatalf("len(Transfers)=%d, want 2", len(got.Transfers))
	}

	assertTransferEqual(t, got.Transfers[0], Transfer{
		AmountCents:      100,
		Currency:         "EUR",
		CounterpartyBIC:  "CRLYFRPPTOU",
		CounterpartyIBAN: "EE383680981021245685",
		CounterpartyName: "Bip Bip",
		Description:      "First transfer",
	})
	assertTransferEqual(t, got.Transfers[1], Transfer{
		AmountCents:      250,
		Currency:         "EUR",
		CounterpartyBIC:  "ZDRPLBQI",
		CounterpartyIBAN: "DE9935420810036209081725212",
		CounterpartyName: "Wile E Coyote",
		Description:      "Second transfer",
	})
}

func TestCommandCanonicalHash(t *testing.T) {
	t.Parallel()

	t.Run("stable_for_semantically_identical_normalized_requests", func(t *testing.T) {
		t.Parallel()

		first := mutateRequest(minimalRequest(), func(req *BulkRequest) {
			req.OrganizationBIC = " OIVUSCLQXXX "
			req.CreditTransfers[0].Amount = "1.2"
			req.CreditTransfers[0].CounterpartyName = " Bip Bip "
		})
		second := mutateRequest(minimalRequest(), func(req *BulkRequest) {
			req.CreditTransfers[0].Amount = "1.20"
		})

		firstCommand, err := BuildCommand(first)
		if err != nil {
			t.Fatalf("BuildCommand(first) returned error: %v", err)
		}
		secondCommand, err := BuildCommand(second)
		if err != nil {
			t.Fatalf("BuildCommand(second) returned error: %v", err)
		}

		firstHash, err := firstCommand.CanonicalHash()
		if err != nil {
			t.Fatalf("CanonicalHash(first) returned error: %v", err)
		}
		secondHash, err := secondCommand.CanonicalHash()
		if err != nil {
			t.Fatalf("CanonicalHash(second) returned error: %v", err)
		}

		if firstHash != secondHash {
			t.Fatalf("hashes differ for equivalent commands: %q != %q", firstHash, secondHash)
		}
	})

	t.Run("differs_when_same_transfers_are_reordered", func(t *testing.T) {
		t.Parallel()

		first := twoTransferRequest()
		second := twoTransferRequest()
		second.CreditTransfers[0], second.CreditTransfers[1] = second.CreditTransfers[1], second.CreditTransfers[0]

		firstCommand, err := BuildCommand(first)
		if err != nil {
			t.Fatalf("BuildCommand(first) returned error: %v", err)
		}
		secondCommand, err := BuildCommand(second)
		if err != nil {
			t.Fatalf("BuildCommand(second) returned error: %v", err)
		}

		firstHash, err := firstCommand.CanonicalHash()
		if err != nil {
			t.Fatalf("CanonicalHash(first) returned error: %v", err)
		}
		secondHash, err := secondCommand.CanonicalHash()
		if err != nil {
			t.Fatalf("CanonicalHash(second) returned error: %v", err)
		}

		if firstHash == secondHash {
			t.Fatalf("hashes matched after transfer reorder: %q", firstHash)
		}
	})

	tests := []struct {
		name   string
		mutate func(*BulkRequest)
	}{
		{
			name: "differs_when_amount_differs",
			mutate: func(req *BulkRequest) {
				req.CreditTransfers[0].Amount = "1.21"
			},
		},
		{
			name: "differs_when_transfer_content_differs",
			mutate: func(req *BulkRequest) {
				req.CreditTransfers[0].Description = "Different description"
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			baseCommand, err := BuildCommand(minimalRequest())
			if err != nil {
				t.Fatalf("BuildCommand(base) returned error: %v", err)
			}
			changedCommand, err := BuildCommand(mutateRequest(minimalRequest(), tc.mutate))
			if err != nil {
				t.Fatalf("BuildCommand(changed) returned error: %v", err)
			}

			baseHash, err := baseCommand.CanonicalHash()
			if err != nil {
				t.Fatalf("CanonicalHash(base) returned error: %v", err)
			}
			changedHash, err := changedCommand.CanonicalHash()
			if err != nil {
				t.Fatalf("CanonicalHash(changed) returned error: %v", err)
			}

			if baseHash == changedHash {
				t.Fatalf("hashes matched after command change: %q", baseHash)
			}
		})
	}
}

type fieldCode struct {
	field string
	code  string
}

func assertFieldCodes(t *testing.T, err error, want []fieldCode) {
	t.Helper()

	var validationError *ValidationError
	if !errors.As(err, &validationError) {
		t.Fatalf("error type=%T, want *ValidationError", err)
	}

	for _, expected := range want {
		if !hasFieldCode(validationError.Fields, expected) {
			t.Fatalf("missing field error {%s %s}; got %#v", expected.field, expected.code, validationError.Fields)
		}
	}
}

func hasFieldCode(fieldErrors []FieldError, want fieldCode) bool {
	for _, fieldError := range fieldErrors {
		if fieldError.Field == want.field && fieldError.Code == want.code {
			return true
		}
	}
	return false
}

func minimalRequest() BulkRequest {
	return BulkRequest{
		OrganizationBIC:  "OIVUSCLQXXX",
		OrganizationIBAN: "FR10474608000002006107XXXXX",
		CreditTransfers: []CreditTransferRequest{
			validTransfer("1.23"),
		},
	}
}

func validTransfer(amount string) CreditTransferRequest {
	return CreditTransferRequest{
		Amount:           amount,
		Currency:         "EUR",
		CounterpartyBIC:  "CRLYFRPPTOU",
		CounterpartyIBAN: "EE383680981021245685",
		CounterpartyName: "Bip Bip",
		Description:      "Wonderland/4410",
	}
}

func twoTransferRequest() BulkRequest {
	return BulkRequest{
		OrganizationBIC:  "OIVUSCLQXXX",
		OrganizationIBAN: "FR10474608000002006107XXXXX",
		CreditTransfers: []CreditTransferRequest{
			{
				Amount:           "1.00",
				Currency:         "EUR",
				CounterpartyBIC:  " CRLYFRPPTOU ",
				CounterpartyIBAN: " EE383680981021245685 ",
				CounterpartyName: " Bip Bip ",
				Description:      " First transfer ",
			},
			{
				Amount:           "2.50",
				Currency:         "EUR",
				CounterpartyBIC:  " ZDRPLBQI ",
				CounterpartyIBAN: " DE9935420810036209081725212 ",
				CounterpartyName: " Wile E Coyote ",
				Description:      " Second transfer ",
			},
		},
	}
}

func assertTransferEqual(t *testing.T, got Transfer, want Transfer) {
	t.Helper()

	if got != want {
		t.Fatalf("transfer=%#v, want %#v", got, want)
	}
}

func mutateRequest(req BulkRequest, mutate func(*BulkRequest)) BulkRequest {
	mutate(&req)
	return req
}

func loadRequest(t *testing.T, path string) BulkRequest {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}

	var req BulkRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("unmarshal fixture %s: %v", path, err)
	}
	return req
}
