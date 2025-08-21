package indicators

import "github.com/shopspring/decimal"

// testData is a shared slice of decimal.Decimal values used across indicator tests.
// It represents 50 price points for realistic market scenarios.
var testData = []decimal.Decimal{
	decimal.NewFromFloat(100.0), decimal.NewFromFloat(101.5), decimal.NewFromFloat(99.8), decimal.NewFromFloat(102.1), decimal.NewFromFloat(104.3),
	decimal.NewFromFloat(103.7), decimal.NewFromFloat(105.2), decimal.NewFromFloat(107.1), decimal.NewFromFloat(106.4), decimal.NewFromFloat(108.9),
	decimal.NewFromFloat(110.2), decimal.NewFromFloat(109.1), decimal.NewFromFloat(111.5), decimal.NewFromFloat(113.2), decimal.NewFromFloat(112.8),
	decimal.NewFromFloat(114.6), decimal.NewFromFloat(116.3), decimal.NewFromFloat(115.7), decimal.NewFromFloat(117.9), decimal.NewFromFloat(119.4),
	decimal.NewFromFloat(118.2), decimal.NewFromFloat(120.7), decimal.NewFromFloat(122.1), decimal.NewFromFloat(121.5), decimal.NewFromFloat(123.8),
	decimal.NewFromFloat(125.3), decimal.NewFromFloat(124.9), decimal.NewFromFloat(126.4), decimal.NewFromFloat(128.1), decimal.NewFromFloat(127.6),
	decimal.NewFromFloat(129.3), decimal.NewFromFloat(131.0), decimal.NewFromFloat(130.4), decimal.NewFromFloat(132.7), decimal.NewFromFloat(134.2),
	decimal.NewFromFloat(133.8), decimal.NewFromFloat(135.5), decimal.NewFromFloat(137.1), decimal.NewFromFloat(136.7), decimal.NewFromFloat(138.4),
	decimal.NewFromFloat(140.0), decimal.NewFromFloat(139.6), decimal.NewFromFloat(141.3), decimal.NewFromFloat(142.8), decimal.NewFromFloat(142.4),
	decimal.NewFromFloat(144.1), decimal.NewFromFloat(145.6), decimal.NewFromFloat(145.2), decimal.NewFromFloat(146.9), decimal.NewFromFloat(148.5),
}
