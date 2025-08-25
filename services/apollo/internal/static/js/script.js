$(document).ready(function () {
  // Toggle dropdown on button click
  $('#exportButton').on('click', function (e) {
    e.stopPropagation(); // prevent document click handler from firing
    $('#exportOptions').toggleClass('show');
  });

  // Tab switching functionality
  $('.tab').on('click', function (e) {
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

  // Sort tables on header click
  $(".card-table th").click(function () {
    console.log("ASD")
    const table = $(this).closest("table");
    const tbody = table.find("tbody");
    const index = $(this).index();
    const ascending = !$(this).hasClass("asc");

    // reset classes on all headers
    table.find("th").removeClass("asc desc");
    $(this).toggleClass("asc", ascending).toggleClass("desc", !ascending);

    const rows = tbody.find("tr").get();

    rows.sort(function (a, b) {
      let x = $(a).children("td").eq(index).text().trim();
      let y = $(b).children("td").eq(index).text().trim();

      // numeric check
      if ($.isNumeric(x) && $.isNumeric(y)) {
        x = parseFloat(x);
        y = parseFloat(y);
      }

      if (x < y) return ascending ? -1 : 1;
      if (x > y) return ascending ? 1 : -1;
      return 0;
    });

    $.each(rows, function (_, row) {
      tbody.append(row);
    });
  });
});
