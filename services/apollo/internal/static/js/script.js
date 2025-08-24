$(document).ready(function () {
    // Toggle dropdown on button click
    $('#exportButton').on('click', function (e) {
        e.stopPropagation(); // prevent document click handler from firing
        $('#exportOptions').toggleClass('show');
    });

    // Tab switching functionality
      $('.tab').on('click', function(e) {
        e.preventDefault();
        
        // Get the target tab from data attribute
        const targetTab = $(this).data('tab');
        
        // Remove active class from all tabs and tab contents
        $('.tab').removeClass('active');
        $('.tab-content').removeClass('active').hide();
        
        // Add active class to clicked tab
        $(this).addClass('active');
        
        // Show corresponding tab content
        $('#' + targetTab + '-tab').addClass('active').show();
      });

});

// // Close dropdown when clicking outside
// $(document).on('click', function (event) {
//     const $exportDropdown = $('.card-dropdown-dropdown');
//     const $exportOptions = $('#exportOptions');

//     if (
//         !$exportDropdown.is(event.target) &&
//         $exportDropdown.has(event.target).length === 0
//     ) {
//         $exportOptions.removeClass('show');
//     }
//     const container = document.getElementById('chart');

// // Create chart instance
// const chart = LightweightCharts.createChart(container, {
//     autoSize: true,
//     layout: {
//         background: { color: '#16181c' },
//         textColor: '#d7dfeb',
//     },
//     grid: {
//         vertLines: { color: 'rgba(255,255,255,0.1)' },
//         horzLines: { color: 'rgba(255,255,255,0.1)' },
//     },
// });

// // ✅ Candlestick series (requires v3+)
// const candleSeries = chart.addCandlestickSeries({
//     upColor: '#26a69a',
//     downColor: '#ef5350',
//     borderUpColor: '#26a69a',
//     borderDownColor: '#ef5350',
//     wickUpColor: '#26a69a',
//     wickDownColor: '#ef5350',
// });

// // Example data
// // Generate 100 days of mock candlestick data starting from 2025-08-20
// (function () {
//     function pad(n) { return n < 10 ? '0' + n : n; }
//     function addDays(date, days) {
//         const d = new Date(date);
//         d.setDate(d.getDate() + days);
//         return d;
//     }
//     // Start from 2025-08-20
//     const startDate = new Date('2025-08-20');
//     let lastClose = 100;
//     const data = [];
//     for (let i = 0; i < 100; i++) {
//         // Skip weekends (Saturday=6, Sunday=0)
//         let date = addDays(startDate, i);
//         while (date.getDay() === 0 || date.getDay() === 6) {
//             i++;
//             date = addDays(startDate, i);
//         }
//         const open = lastClose + (Math.random() - 0.5) * 4;
//         const close = open + (Math.random() - 0.5) * 6;
//         const high = Math.max(open, close) + Math.random() * 3;
//         const low = Math.min(open, close) - Math.random() * 3;
//         data.push({
//             time: date.getFullYear() + '-' + pad(date.getMonth() + 1) + '-' + pad(date.getDate()),
//             open: Math.round(open * 100) / 100,
//             high: Math.round(high * 100) / 100,
//             low: Math.round(low * 100) / 100,
//             close: Math.round(close * 100) / 100,
//         });
//         lastClose = close;
//     }
//     candleSeries.setData(data);
// })();

// new ResizeObserver(entries => {
//     if (entries.length === 0) return;
//     const { width, height } = entries[0].contentRect;
//     chart.resize(width, height);
// }).observe(container);
//     });
// });