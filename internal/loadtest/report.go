package loadtest

import (
	"fmt"
	"strings"
)

func (r Report) String() string {
	if r.ValidationError != nil {
		return fmt.Sprintf("Relatório do teste de carga\nErro de validação: %v\n", r.ValidationError)
	}
	var output strings.Builder
	fmt.Fprintln(&output, "Relatório do teste de carga")
	fmt.Fprintf(&output, "Tempo total: %s\n", r.TotalTime.Round(10e6))
	fmt.Fprintf(&output, "Total de requisições: %d\n", r.TotalRequests)
	fmt.Fprintf(&output, "HTTP 200: %d\n", r.SuccessfulRequests)
	fmt.Fprintln(&output, "Outros códigos de status HTTP:")
	if len(r.OtherStatusCodes) == 0 {
		fmt.Fprintln(&output, "  nenhum")
	}
	for _, status := range r.OtherStatusCodes {
		fmt.Fprintf(&output, "  %d: %d\n", status, r.StatusCodes[status])
	}
	fmt.Fprintf(&output, "Requisições com falha: %d\n", r.FailedRequests)
	return output.String()
}
