package handlers

import (
	"e-commerce-practice/database"
	"e-commerce-practice/util"
	"net/http"
	"strconv"
)

func GetProductByID(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("id")
	pId, err := strconv.Atoi(productID)
	if err != nil {
		http.Error(w, "Invalid product ID", 400)
		return
	}

	for _, product := range database.ProductList {
		if product.ID == pId {
			util.SendData(w, product, 200)
			return

		}

	}
	util.SendData(w, "Baiye, kono data no paiye", 404)
}
