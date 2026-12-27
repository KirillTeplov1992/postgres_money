package handlers
/*if transaction.CategoryName == "Перевод -" || transaction.CategoryName == "Перевод +"{
		if transaction.CategoryName == "Перевод -"{
			transactionM := transaction
			transactionP, err := h.mainRep.TransactionRep.GetTransaction(id+1)
			if err != nil{
				h.logger.Fatal(err)
			}
			c := templates.GetTransfer(transactionM, transactionP, accList)
			if err := templates.Layout(c, "Меняем перевод").Render(r.Context(), w); err != nil{
				h.logger.Fatal(err)
			}		
		} else {
			transactionP := transaction
			transactionM, err := h.mainRep.TransactionRep.GetTransaction(id-1)
			if err != nil{
				h.logger.Fatal(err)
			}
			c := templates.GetTransfer(transactionM, transactionP, accList)
			if err := templates.Layout(c, "Меняем перевод").Render(r.Context(), w); err != nil{
				h.logger.Fatal(err)
			}
		}
	} else{
		if !transaction.IsIncome{
			expenseList, err := h.mainRep.CategoryRep.GetExpenses()
			if err != nil{
				h.logger.Fatal(err)
			}
			c := templates.GetTransaction(accList, expenseList, transaction)
			if err := templates.Layout(c, "Меняем транзакцию").Render(r.Context(), w); err != nil{
				h.logger.Fatal(err)
			}
		} else {
			incomList, err := h.mainRep.CategoryRep.GetIncoms()
			if err != nil{
				h.logger.Fatal(err)
			}
			c := templates.GetTransaction(accList, incomList, transaction)
			if err := templates.Layout(c, "Меняем транзакцию").Render(r.Context(), w); err != nil{
				h.logger.Fatal(err)
			}
		}
	}*/