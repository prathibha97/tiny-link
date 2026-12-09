package shortener

type Repository interface {
	Save(mapping URLMapping)
	Get(code string) (URLMapping, bool)
}
