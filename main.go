package main

import (
	"errors"
	"fmt"
)

// ===== Interface =====

// PaymentProcessor defines the behavior of any payment method.
type PaymentProcessor interface {
	ProcessPayment(amount float64) (Receipt, error)
	GetCommission() float64
	GetName() string
	Validate(amount float64) error
	GetBalance() float64
}

// Receipt Struct

type Receipt struct {
	MethodName string
	Amount     float64
	Fee        float64
	Total      float64
	Success    bool
	Message    string
}

// PaymentSystem 

type PaymentSystem struct {
	processors []PaymentProcessor
}

// AddProcessor Adds A New Payment Processor to the system.
func (ps *PaymentSystem) AddProcessor(p PaymentProcessor) {
	ps.processors = append(ps.processors, p)
}

// ProcessPayment chooses a processor by index and processes a payment.
func (ps *PaymentSystem) ProcessPayment(index int, amount float64) (Receipt, error) {
	if index < 0 || index >= len(ps.processors) {
		return Receipt{}, errors.New("invalid payment method")
	}
	processor := ps.processors[index]

	if err := processor.Validate(amount); err != nil {
		return Receipt{}, err
	}
	return processor.ProcessPayment(amount)
}

// ShowAvailableMethods shows all processors.
func (ps *PaymentSystem) ShowAvailableMethods() {
	fmt.Println("Payment System: ")
	fmt.Println("Available payment methods:")
	for i, p := range ps.processors {
		fmt.Printf("%d. %s (balance: %.2f USD, fee: %.1f%%)\n", i+1, p.GetName(), p.GetBalance(), p.GetCommission())
	}
	fmt.Println()
}

// Payment Processors 

// CreditCard
type CreditCard struct {
	balance float64
}

func (c *CreditCard) ProcessPayment(amount float64) (Receipt, error) {
	fee := amount * c.GetCommission() / 100
	total := amount + fee
	if total > c.balance {
		return Receipt{}, errors.New("insufficient funds on credit card")
	}
	c.balance -= total
	return Receipt{c.GetName(), amount, fee, total, true, "Payment successful!"}, nil
}
func (c *CreditCard) GetCommission() float64  { return 1.5 }
func (c *CreditCard) GetName() string         { return "Credit Card" }
func (c *CreditCard) GetBalance() float64     { return c.balance }
func (c *CreditCard) Validate(amount float64) error {
	if amount < 10 {
		return fmt.Errorf("minimum amount is 10.00 USD")
	}
	if amount > 50000 {
		return fmt.Errorf("maximum amount is 50000.00 USD")
	}
	return nil
}

// PayPal
type PayPal struct {
	balance float64
}

func (p *PayPal) ProcessPayment(amount float64) (Receipt, error) {
	fee := amount * p.GetCommission() / 100
	total := amount + fee
	if total > p.balance {
		return Receipt{}, errors.New("insufficient PayPal funds")
	}
	p.balance -= total
	return Receipt{p.GetName(), amount, fee, total, true, "Payment successful!"}, nil
}
func (p *PayPal) GetCommission() float64  { return 3.5 }
func (p *PayPal) GetName() string         { return "PayPal" }
func (p *PayPal) GetBalance() float64     { return p.balance }
func (p *PayPal) Validate(amount float64) error {
	if amount < 10 {
		return fmt.Errorf("minimum amount is 10.00 USD")
	}
	if amount > 50000 {
		return fmt.Errorf("maximum amount is 50000.00 USD")
	}
	return nil
}

// Cash
type Cash struct{}

func (c *Cash) ProcessPayment(amount float64) (Receipt, error) {
	return Receipt{c.GetName(), amount, 0, amount, true, "Payment accepted (cash)!"}, nil
}
func (c *Cash) GetCommission() float64  { return 0.0 }
func (c *Cash) GetName() string         { return "Cash" }
func (c *Cash) GetBalance() float64     { return 999999 } // unlimited for simulation
func (c *Cash) Validate(amount float64) error {
	if amount < 10 {
		return fmt.Errorf("minimum amount is 10.00 USD")
	}
	if amount > 50000 {
		return fmt.Errorf("maximum amount is 50000.00 USD")
	}
	return nil
}

// BankTransfer
type BankTransfer struct {
	balance float64
}

func (b *BankTransfer) ProcessPayment(amount float64) (Receipt, error) {
	fee := amount * b.GetCommission() / 100
	total := amount + fee
	if total > b.balance {
		return Receipt{}, errors.New("insufficient funds on bank account")
	}
	b.balance -= total
	return Receipt{b.GetName(), amount, fee, total, true, "Transfer completed!"}, nil
}
func (b *BankTransfer) GetCommission() float64  { return 2.0 }
func (b *BankTransfer) GetName() string         { return "Bank Transfer" }
func (b *BankTransfer) GetBalance() float64     { return b.balance }
func (b *BankTransfer) Validate(amount float64) error {
	if amount < 10 {
		return fmt.Errorf("minimum amount is 10.00 USD")
	}
	if amount > 50000 {
		return fmt.Errorf("maximum amount is 50000.00 USD")
	}
	return nil
}

// Printing Function 

func printPaymentResult(p PaymentProcessor, r Receipt) {
	fmt.Println("----- Payment Result -----")
	fmt.Printf("💳 Method: %s\n", p.GetName())
	if r.Success {
		fmt.Println("✅", r.Message)
	} else {
		fmt.Println("❌", r.Message)
	}
	fmt.Printf("💰 Amount: %.2f USD\n", r.Amount)
	fmt.Printf("💸 Fee: %.2f USD\n", r.Fee)
	fmt.Printf("📊 Total: %.2f USD\n", r.Total)
	fmt.Printf("💵 Remaining Balance: %.2f USD\n", p.GetBalance())
}

// Main Function 

func main() {
	var creditStart, paypalStart, bankStart float64

	fmt.Print("Enter starting balance for Credit Card: ")
	fmt.Scan(&creditStart)
	fmt.Print("Enter starting balance for PayPal: ")
	fmt.Scan(&paypalStart)
	fmt.Print("Enter starting balance for Bank Transfer: ")
	fmt.Scan(&bankStart)

	system := PaymentSystem{}
	system.AddProcessor(&CreditCard{balance: creditStart})
	system.AddProcessor(&PayPal{balance: paypalStart})
	system.AddProcessor(&Cash{})
	system.AddProcessor(&BankTransfer{balance: bankStart})

	system.ShowAvailableMethods()

	var method int
	var amount float64
	fmt.Print("Choose a payment method (1-4): ")
	fmt.Scan(&method)
	fmt.Print("Enter payment amount (USD): ")
	fmt.Scan(&amount)

	receipt, err := system.ProcessPayment(method-1, amount)
	if err != nil {
		fmt.Println("❌ Error:", err)
		return
	}

	printPaymentResult(system.processors[method-1], receipt)
}
