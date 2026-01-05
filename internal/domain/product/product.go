package product

// Product aggregate
type Product struct {
	id       uint
	code     string
	price    float64
	category Category
	variants []Variant
}

type Category struct {
	name string
	code string
}

type Variant struct {
	id        uint
	productID uint
	name      string
	sku       string
	price     float64
}

type VariantView struct {
	Id        uint
	ProductID uint
	Name      string
	Sku       string
	Price     float64
}

// read only methods
func (p Product) ID() uint             { return p.id }
func (p Product) Code() string         { return p.code }
func (p Product) Price() float64       { return p.price }
func (p Product) CategoryName() string { return p.category.name }
func (p Product) CategoryCode() string { return p.category.code }
func (p Product) Variants() []VariantView {
	views := make([]VariantView, 0)
	for _, variant := range p.variants {
		views = append(views, VariantView{
			Id:        variant.id,
			ProductID: variant.productID,
			Name:      variant.name,
			Sku:       variant.sku,
			Price:     variant.price,
		})
	}
	return views
}

func New(id uint, code string, price float64) Product {
	return Product{
		id:    id,
		code:  code,
		price: price,
	}
}

func NewProduct(id uint, code, categoryName, categoryCode string, price float64) Product {
	return Product{
		id:       id,
		code:     code,
		category: Category{name: categoryName, code: categoryCode},
		price:    price,
	}
}

func (p *Product) AddVarient(id, productID uint, name string, sku string, price float64) {
	p.variants = append(p.variants, Variant{
		id:        id,
		productID: productID,
		name:      name,
		sku:       sku,
		price:     price,
	})
}
