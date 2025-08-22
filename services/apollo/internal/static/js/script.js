$(document).ready(function () {
    // Toggle dropdown on button click
    $('#exportButton').on('click', function (e) {
        e.stopPropagation(); // prevent document click handler from firing
        $('#exportOptions').toggleClass('show');
    });

    // Close dropdown when clicking outside
    $(document).on('click', function (event) {
        const $exportDropdown = $('.dropdown-dropdown');
        const $exportOptions = $('#exportOptions');

        if (
            !$exportDropdown.is(event.target) &&
            $exportDropdown.has(event.target).length === 0
        ) {
            $exportOptions.removeClass('show');
        }
    });
});
