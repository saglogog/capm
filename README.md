# CAPM Estimation in Go

A Go implementation of the Capital Asset Pricing Model (CAPM) using Ordinary Least Squares (OLS) regression on 473 months of Microsoft (`MSFT`) and market excess returns.

## What It Computes
- **Alpha ($\alpha$) and Beta ($\beta$)** via OLS regression of asset excess returns against market excess returns
- **Variance decomposition:** Total, explained, and residual sums of squares (TSS, ESS, RSS)
- **Model fit & significance:** Coefficient of determination ($R^2$) and overall $F$-statistic

## Sample Results (MSFT, 473 Monthly Observations)
| Metric | Value |
| --- | --- |
| $\alpha$ (monthly) | ~0.96% |
| $\beta$ | ~1.17 |
| $R^2$ | ~0.33 |
| $F$-statistic | ~232 |

## Project Structure
- `main.go` — CSV data loading, excess-return calculations, and OLS regression
- `project_data/` — Historical stock, market, and risk-free rate datasets
- `go.mod` / `go.sum` — Go module configuration

## How to Run
```bash
git clone [https://github.com/saglogog/capm.git](https://github.com/saglogog/capm.git)
cd capm
go run .
