// database/seeds/manufacturers.go
package seeds

import "github.com/syeali-bp/go-practice/internal/catalog/models"

var DefaultManufacturers = []models.Manufacturer{
    // Electronics/Mobile
    {
        Name:    "Samsung Electronics",
        Country: "KR",
        Website: "https://www.samsung.com",
        LogoURL: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTOwhD75-JxVFZsvONnEgpUCdBdq8aPzB-IDjrobiyYig&s=10",
        Status:  "active",
    },
    {
        Name:    "Apple Inc.",
        Country: "US",
        Website: "https://www.apple.com",
        LogoURL: "https://1000logos.net/wp-content/uploads/2016/10/Apple_logo_grey.png",
        Status:  "active",
    },
    {
        Name:    "Xiaomi Corporation",
        Country: "CN",
        Website: "https://www.mi.com",
        LogoURL: "https://1000logos.net/wp-content/uploads/2021/08/Xiaomi-logo.jpg",
        Status:  "active",
    },
    
    // Beverages/FMCG
    {
        Name:    "The Coca-Cola Company",
        Country: "US",
        Website: "https://www.coca-colacompany.com",
        LogoURL: "https://cdn.example.com/logos/cocacola-co.png",
        Status:  "active",
    },
    {
        Name:    "PepsiCo Inc.",
        Country: "US",
        Website: "https://www.pepsico.com",
        LogoURL: "https://cdn.example.com/logos/pepsico.png",
        Status:  "active",
    },
    {
        Name:    "Nestlé S.A.",
        Country: "CH",
        Website: "https://www.nestle.com",
        LogoURL: "https://cdn.example.com/logos/nestle.png",
        Status:  "active",
    },
    
    // Dairy
    {
        Name:    "Gujarat Cooperative Milk Marketing Federation",
        Country: "IN",
        Website: "https://www.amul.com",
        LogoURL: "https://cdn.example.com/logos/amul.png",
        Status:  "active",
    },
    
    // Construction
    {
        Name:    "Tata Steel Limited",
        Country: "IN",
        Website: "https://www.tatasteel.com",
        LogoURL: "https://cdn.example.com/logos/tata-steel.png",
        Status:  "active",
    },
    {
        Name:    "UltraTech Cement Limited",
        Country: "IN",
        Website: "https://www.ultratechcement.com",
        LogoURL: "https://cdn.example.com/logos/ultratech.png",
        Status:  "active",
    },
    
    // Computer
    {
        Name:    "Kingston Technology",
        Country: "US",
        Website: "https://www.kingston.com",
        LogoURL: "https://cdn.example.com/logos/kingston.png",
        Status:  "active",
    },
    {
        Name:    "Western Digital Corporation",
        Country: "US",
        Website: "https://www.westerndigital.com",
        LogoURL: "https://cdn.example.com/logos/wd.png",
        Status:  "active",
    },
}