const form = document.getElementById('orderForm');
const result = document.getElementById('result');
const orderContent = document.getElementById('orderContent');

function setText(elementId, text) {
  const element = document.getElementById(elementId);
  if (element) {
    element.textContent = text || 'N/A';
  }
}

function formatDate(dateString) {
  try {
    const date = new Date(dateString);
    return date.toLocaleDateString('en-EN');
  } catch (e) {
    return dateString;
  }
}

function populateOrderInfo(data) {
  setText('order-uid', data.order_uid);
  setText('track-number', data.track_number);
  setText('entry', data.entry);
  setText('locale', data.locale);
  setText('customer-id', data.customer_id);
  setText('delivery-service', data.delivery_service);
  setText('date-created', formatDate(data.date_created));
}

function populateDeliveryInfo(delivery) {
  setText('delivery-name', delivery.name);
  setText('delivery-phone', delivery.phone);
  setText('delivery-zip', delivery.zip);
  setText('delivery-city', delivery.city);
  setText('delivery-address', delivery.address);
  setText('delivery-region', delivery.region);
  setText('delivery-email', delivery.email);
}

function populatePaymentInfo(payment) {
  setText('payment-transaction', payment.transaction);
  setText('payment-currency', payment.currency);
  setText('payment-provider', payment.provider);
  setText('payment-amount', payment.amount.toLocaleString());
  setText('payment-bank', payment.bank);
  setText('payment-delivery-cost', payment.delivery_cost);
  setText('payment-goods-total', payment.goods_total.toLocaleString());
  setText('payment-custom-fee', payment.custom_fee);
}

function populateItemsTable(items) {
  const tbody = document.getElementById('itemsTableBody');
  tbody.innerHTML = '';

  items.forEach((item) => {
    const row = document.createElement('tr');
    row.innerHTML = `
        <td>${item.chrt_id}</td>
        <td>${item.track_number}</td>
        <td>${item.price}</td>
        <td>${item.rid}</td>
        <td>${item.name}</td>
        <td>${item.sale}</td>
        <td>${item.size}</td>
        <td>${item.total_price}</td>
        <td>${item.nm_id}</td>
        <td>${item.brand}</td>
        <td>${item.status}</td>
    `;
    tbody.appendChild(row);
  });
}

function displayOrderData(data) {
  populateOrderInfo(data);
  populateDeliveryInfo(data.delivery);
  populatePaymentInfo(data.payment);
  populateItemsTable(data.items);
}

form.addEventListener('submit', async (e) => {
  e.preventDefault();

  const formData = new FormData(form);
  const orderUID = formData.get('orderUID');

  if (!orderUID.trim()) {
    alert('Please, enter Order UID');
    return;
  }

  const url = `http://localhost:8081/order/${encodeURIComponent(orderUID)}`;

  const submitBtn = form.querySelector('button');
  submitBtn.disabled = true;
  submitBtn.textContent = 'Loading...';

  try {
    const response = await fetch(url, {
      method: 'GET',
      headers: { Accept: 'application/json' },
    });

    const data = await response.json();

    if (!response.ok) {
      result.style.display = 'block';
      result.innerHTML = `<div class="error">error: ${data.error}<br>statusCode: ${data.status}</div>`;
      return;
    }

    displayOrderData(data);
    orderContent.style.display = 'block';
  } catch (err) {
    result.style.display = 'block';
    result.innerHTML = `<div class="error">Network Error: ${err.message}</div>`;
  } finally {
    submitBtn.disabled = false;
    submitBtn.textContent = 'Search';
  }
});
