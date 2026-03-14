// ===== MOLECULE: FilterChip =====
// Manages filter chip clicks and dropdown popovers.
// Depends on globals defined in app.js:
//   activeFilter, groupFilter, orderFilter, dropdownPopover, renderChatList, refreshIcons

let activeDropdownChip = null;

function initFilterChips() {
  const filterChips = document.querySelectorAll('.chip[data-filter]');

  filterChips.forEach(chip => {
    chip.addEventListener('click', (e) => {
      e.stopPropagation();
      const filter = chip.dataset.filter;

      if (filter === 'grupo') {
        if (activeDropdownChip === chip && dropdownPopover.classList.contains('visible')) {
          dropdownPopover.classList.remove('visible');
          activeDropdownChip = null;
          return;
        }
        showGroupDropdown(chip);
        return;
      }

      if (filter === 'ordenes') {
        if (activeDropdownChip === chip && dropdownPopover.classList.contains('visible')) {
          dropdownPopover.classList.remove('visible');
          activeDropdownChip = null;
          return;
        }
        showOrderDropdown(chip);
        return;
      }

      // Toggle filter
      if (activeFilter === filter) {
        activeFilter = null;
        filterChips.forEach(c => c.classList.remove('chip-active'));
      } else {
        activeFilter = filter;
        filterChips.forEach(c => { if (c.dataset.filter !== 'grupo') c.classList.remove('chip-active'); });
        chip.classList.add('chip-active');
      }

      renderChatList();
    });
  });
}

function showGroupDropdown(chip) {
  activeDropdownChip = chip;
  const rect = chip.getBoundingClientRect();
  const options = [
    { label: 'Todos los grupos', value: null },
    { label: 'Privados', value: 'privados' },
    { label: 'Generales', value: 'generales' },
    { label: 'Favoritos', value: 'favoritos' }
  ];

  dropdownPopover.innerHTML = options.map(opt =>
    `<div class="dropdown-item ${groupFilter !== null && groupFilter === opt.value ? 'active' : ''}" data-group-value="${opt.value}">${opt.label}</div>`
  ).join('');

  dropdownPopover.style.left = rect.left + 'px';
  dropdownPopover.style.top = (rect.bottom + 4) + 'px';
  dropdownPopover.classList.add('visible');

  dropdownPopover.querySelectorAll('.dropdown-item').forEach(item => {
    item.addEventListener('click', (e) => {
      e.stopPropagation();
      const val = item.dataset.groupValue;
      groupFilter = val === 'null' ? null : val;

      const grupoChip = document.querySelector('.chip[data-filter="grupo"]');
      if (groupFilter) {
        grupoChip.classList.add('has-filter');
        grupoChip.innerHTML = `${item.textContent} <i data-lucide="chevron-down"></i>`;
      } else {
        grupoChip.classList.remove('has-filter');
        grupoChip.innerHTML = `Grupo <i data-lucide="chevron-down"></i>`;
      }
      refreshIcons();

      dropdownPopover.classList.remove('visible');
      activeDropdownChip = null;
      renderChatList();
    });
  });
}

function showOrderDropdown(chip) {
  activeDropdownChip = chip;
  const rect = chip.getBoundingClientRect();
  const options = [
    { label: 'Todas las órdenes', value: 'all' },
    { label: 'Order capture', value: 'order-capture' },
    { label: 'Flash orders', value: 'flash-orders' }
  ];

  dropdownPopover.innerHTML = options.map(opt =>
    `<div class="dropdown-item ${orderFilter === opt.value ? 'active' : ''}" data-order-value="${opt.value}">${opt.label}</div>`
  ).join('');

  dropdownPopover.style.left = rect.left + 'px';
  dropdownPopover.style.top = (rect.bottom + 4) + 'px';
  dropdownPopover.classList.add('visible');

  dropdownPopover.querySelectorAll('.dropdown-item').forEach(item => {
    item.addEventListener('click', (e) => {
      e.stopPropagation();
      const clicked = item.dataset.orderValue;

      if (clicked === orderFilter) {
        orderFilter = null;
        const ordenesChip = document.querySelector('.chip[data-filter="ordenes"]');
        ordenesChip.classList.remove('has-filter');
        ordenesChip.innerHTML = `Órdenes <i data-lucide="chevron-down"></i>`;
        refreshIcons();
        dropdownPopover.classList.remove('visible');
        activeDropdownChip = null;
        renderChatList();
        return;
      }

      orderFilter = clicked;

      const ordenesChip = document.querySelector('.chip[data-filter="ordenes"]');
      const labelMap = { 'all': 'Órdenes', 'order-capture': 'Order capture', 'flash-orders': 'Flash orders' };
      ordenesChip.classList.add('has-filter');
      ordenesChip.innerHTML = `${labelMap[orderFilter]} <i data-lucide="chevron-down"></i>`;
      refreshIcons();

      dropdownPopover.classList.remove('visible');
      activeDropdownChip = null;
      renderChatList();
    });
  });
}
