package repository

import (
	"cloud.google.com/go/firestore"
)

// ApplyNavigator traduce i parametri dell'URL in filtri per Firestore
func (r *Repository) ApplyNavigator(query firestore.Query, filters map[string]string) firestore.Query {
	// Escludiamo sempre di default i record eliminati in soft-delete
	// a meno che non sia specificato esplicitamente un filtro per vederli.
	query = query.Where("deletedAt", "==", nil)

	for key, value := range filters {
		switch key {
		case "sort":
			if len(value) > 0 && value[0] == '-' {
				// Ordinamento decrescente (es. -createdAt)
				query = query.OrderBy(value[1:], firestore.Desc)
			} else {
				// Ordinamento crescente
				query = query.OrderBy(value, firestore.Asc)
			}
		case "limit":
			// Qui si potrebbe aggiungere la conversione in intero per query.Limit(n)
			// Per semplicità lo omettiamo in questo snippet base
		default:
			// Filtro di uguaglianza standard (es. status=PAID, type=PERSON)
			query = query.Where(key, "==", value)
		}
	}
	return query
}
