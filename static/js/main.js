async function loadCargo(tableId) {
    const res = await fetch('/api/cargo');
    if (res.status === 401) { window.location.href = '/login'; return; }
    const data = await res.json();
    const tbody = document.getElementById(tableId);
    if (tbody) {
        tbody.innerHTML = data.map(c => `
            <tr><td>${c.cargo_id}</td><td>${c.cargo_name}</td><td>${c.weight}</td><td>${c.volume}</td>
            <td>${c.cargo_type}</td><td>${c.status}</td><td>${c.client_id}</td>
            <td><button class="btn-sm" onclick="deleteCargo(${c.cargo_id})">🗑️</button></td></tr>
        `).join('');
    }
}

async function loadVehicles(tableId) {
    const res = await fetch('/api/vehicles');
    const data = await res.json();
    document.getElementById(tableId).innerHTML = data.map(v => `
        <tr><td>${v.vehicle_id}</td><td>${v.license_plate}</td><td>${v.brand}</td>
        <td>${v.load_capacity}</td><td>${v.cargo_volume}</td><td>${v.status}</td>
        <td><button class="btn-sm" onclick="deleteVehicle(${v.vehicle_id})">🗑️</button>
        <select onchange="updateVehicleStatus(${v.vehicle_id}, this.value)"><option>Изменить статус</option>
        <option value="In fleet">В автопарке</option><option value="On route">На маршруте</option>
        <option value="Under repair">На ремонте</option></select></td></tr>
    `).join('');
}

async function loadRoutes(tableId) {
    const res = await fetch('/api/routes');
    const data = await res.json();
    document.getElementById(tableId).innerHTML = data.map(r => `
        <tr><td>${r.route_id}</td><td>${r.departure_address_id}</td><td>${r.delivery_address_id}</td>
        <td>${r.distance}</td><td>${new Date(r.departure_datetime).toLocaleString()}</td>
        <td>${r.confirmation_status}</td>
        <td><button class="btn-sm" onclick="confirmRoute(${r.route_id})">✅</button>
        <button class="btn-sm btn-danger" onclick="deleteRoute(${r.route_id})">🗑️</button></td></tr>
    `).join('');
}

async function loadUsers() {
    const res = await fetch('/api/users');
    const data = await res.json();
    document.getElementById('users-table').innerHTML = data.map(u => `
        <tr><td>${u.user_id}</td><td>${u.login}</td><td>${u.role}</td>
        <td><button class="btn-sm btn-danger" onclick="deleteUser(${u.user_id})">🗑️</button></td></tr>
    `).join('');
}

async function deleteCargo(id) { if(confirm('Удалить груз?')){ await fetch(`/api/cargo/${id}`, {method:'DELETE'}); loadCargo('cargo-table'); } }
async function deleteVehicle(id) { if(confirm('Удалить ТС?')){ await fetch(`/api/vehicles/${id}`, {method:'DELETE'}); loadVehicles('vehicles-table'); } }
async function deleteRoute(id) { if(confirm('Удалить маршрут?')){ await fetch(`/api/routes/${id}`, {method:'DELETE'}); loadRoutes('routes-table'); } }
async function confirmRoute(id) { await fetch(`/api/routes/${id}/confirm`, {method:'PUT'}); loadRoutes('routes-table'); }
async function updateVehicleStatus(id, status) { await fetch(`/api/vehicles/${id}/status`, {method:'PUT', headers:{'Content-Type':'application/json'}, body:JSON.stringify({status})}); loadVehicles('vehicles-table'); }
async function deleteUser(id) { if(confirm('Удалить пользователя?')){ await fetch(`/api/users/${id}`, {method:'DELETE'}); loadUsers(); } }

async function loadUserInfo() {
    const res = await fetch('/api/me');
    const data = await res.json();
    document.getElementById('user-name').innerText = data.login || 'Пользователь';
    document.getElementById('user-role').innerText = data.role || '';
}

window.deleteCargo = deleteCargo; window.deleteVehicle = deleteVehicle; window.deleteRoute = deleteRoute;
window.confirmRoute = confirmRoute; window.updateVehicleStatus = updateVehicleStatus; window.deleteUser = deleteUser;
window.loadCargo = loadCargo; window.loadVehicles = loadVehicles; window.loadRoutes = loadRoutes;