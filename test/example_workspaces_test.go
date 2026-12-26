package test

import (
	"context"
	"fmt"
	"log"

	corvonfse "github.com/corvo-technology/corvo-nfse-go"
)

// The README "Workspaces" example. Compiled by go test, never run.
func Example_workspaces() {
	client := corvonfse.NewClient(corvonfse.Options{APIKey: "corvo_test_..."})
	ctx := context.Background()

	ws, err := client.Workspaces.Create(ctx, corvonfse.WorkspaceCreateParams{
		Name:       "Cliente Exemplo",
		ExternalID: "cliente-42", // the same value again returns the same workspace
	}, "")
	if err != nil {
		log.Fatalf("%s (HTTP %d)", err.Code, err.Status)
	}
	// Store ws.ID next to the client in your database.

	acme := client.WithWorkspace(ws.ID)
	company, err := acme.Companies.Create(ctx, corvonfse.CompanyCreateParams{
		LegalName:        "Empresa Exemplo Ltda",
		TaxID:            "11222333000181",
		TaxRegime:        corvonfse.TaxRegimeMEI,
		MunicipalityCode: "3550308",
	})
	if err != nil {
		log.Fatal(err)
	}
	result, err := acme.Invoices.Create(ctx, corvonfse.InvoiceCreateParams{
		CompanyID:      company.ID,
		Service:        corvonfse.InvoiceServiceInput{Code: "010101", Description: "Consultoria"},
		Amount:         150.50,
		CompetenceDate: "2026-12-25",
	}, "order-42")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Invoice.ID)

	usage, err := client.Workspaces.Usage(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range usage.Workspaces {
		fmt.Println(row.Name, row.Used)
	}
}
