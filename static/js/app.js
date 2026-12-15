const API_BASE = '/api';

let currentPage = 'dashboard';
let metricsInterval = null;
let authToken = localStorage.getItem('vps_token') || null;
let currentUser = localStorage.getItem('vps_user') || null;
let isRoot = localStorage.getItem('vps_root') === 'true';
let wsTerminal = null;
let xtermInstance = null;
let fitAddon = null;

const ROOT_ACTIONS = ['firewall', 'backups', 'services', 'users'];

document.addEventListener('DOMContentLoaded', () => {
    if (authToken && currentUser) {
        showApp();
    } else {
        showLogin();
    }
    initLogin();
});

function initLogin() {
    document.getElementById('loginForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        const user = document.getElementById('loginUser').value;
        const pass = document.getElementById('loginPass').value;
        const errEl = document.getElementById('loginError');
        errEl.style.display = 'none';
        try {
            const res = await fetch(API_BASE + '/auth/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username: user, password: pass })
            });
            const data = await res.json();
            if (!res.ok) {
                errEl.textContent = data.error || 'Error de autenticacion';
                errEl.style.display = 'block';
                return;
            }
            authToken = data.token;
            currentUser = data.username;
            isRoot = data.is_root;
            localStorage.setItem('vps_token', authToken);
            localStorage.setItem('vps_user', currentUser);
            localStorage.setItem('vps_root', String(isRoot));
            showApp();
        } catch (err) {
            errEl.textContent = 'Error de conexion con el servidor';
            errEl.style.display = 'block';
        }
    });
    document.getElementById('logoutBtn').addEventListener('click', () => {
        authToken = null;
        currentUser = null;
        isRoot = false;
        localStorage.removeItem('vps_token');
        localStorage.removeItem('vps_user');
        localStorage.removeItem('vps_root');
        if (wsTerminal) wsTerminal.close();
        showLogin();
    });
}

function showLogin() {
    document.getElementById('loginScreen').style.display = 'flex';
    document.getElementById('appContainer').style.display = 'none';
}

function showApp() {
    document.getElementById('loginScreen').style.display = 'none';
    document.getElementById('appContainer').style.display = 'flex';
    updateUserBadge();
    initNavigation();
    loadPage('dashboard');
}

function updateUserBadge() {
    const badge = document.getElementById('userBadge');
    if (badge) {
        badge.textContent = isRoot ? 'root' : currentUser;
        badge.className = isRoot ? 'badge badge-root' : 'badge badge-user';
    }
}

function checkPermission(page) {
    if (ROOT_ACTIONS.includes(page) && !isRoot) return false;
    return true;
}

function showPermDenied(container, page) {
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">' + page + '</h2></div><div class="perm-denied"><div class="perm-icon">&#128274;</div><h3>Se requieren permisos de root</h3><p>Tu usuario <strong>' + currentUser + '</strong> no tiene permisos de administracion.</p><p>Contacta al administrador del sistema para obtener acceso.</p></div></div>';
}

function initNavigation() {
    document.querySelectorAll('.nav-item').forEach(item => {
        item.addEventListener('click', (e) => {
            e.preventDefault();
            const page = item.dataset.page;
            loadPage(page);
            document.querySelectorAll('.nav-item').forEach(i => i.classList.remove('active'));
            item.classList.add('active');
        });
    });
    document.getElementById('menuToggle').addEventListener('click', () => {
        document.getElementById('sidebar').classList.toggle('open');
    });
}

async function loadPage(page) {
    if (metricsInterval) { clearInterval(metricsInterval); metricsInterval = null; }
    if (page !== 'terminal' && wsTerminal) { wsTerminal.close(); wsTerminal = null; }
    currentPage = page;
    const content = document.getElementById('contentArea');
    content.style.padding = '';
    content.innerHTML = '<div class="loading">Cargando...</div>';
    if (!checkPermission(page)) { showPermDenied(content, page); return; }
    switch (page) {
        case 'dashboard': await loadDashboard(content); break;
        case 'monitoring': await loadMonitoring(content); break;
        case 'services': await loadServices(content); break;
        case 'users': await loadUsers(content); break;
        case 'files': await loadFiles(content); break;
        case 'logs': await loadLogs(content); break;
        case 'firewall': await loadFirewall(content); break;
        case 'backups': await loadBackups(content); break;
        case 'terminal': loadTerminal(content); break;
    }
}

async function fetchAPI(endpoint, options) {
    options = options || {};
    try {
        const headers = options.headers || {};
        if (authToken) { headers['Authorization'] = 'Bearer ' + authToken; }
        const response = await fetch(API_BASE + endpoint, Object.assign({}, options, { headers: headers }));
        if (response.status === 401) {
            authToken = null; currentUser = null; isRoot = false;
            localStorage.removeItem('vps_token');
            localStorage.removeItem('vps_user');
            localStorage.removeItem('vps_root');
            showLogin();
            return null;
        }
        return await response.json();
    } catch (error) {
        console.error('API Error:', error);
        return null;
    }
}

function formatBytes(bytes) {
    if (!bytes || bytes === 0) return '0 B';
    var k = 1024;
    var sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    var i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function formatUptime(seconds) {
    var d = Math.floor(seconds / 86400);
    var h = Math.floor((seconds % 86400) / 3600);
    var m = Math.floor((seconds % 3600) / 60);
    return d + 'd ' + h + 'h ' + m + 'm';
}

function getBarClass(v) {
    if (v < 60) return 'good';
    if (v < 85) return 'warning';
    return 'danger';
}

function showError(c, msg) {
    c.innerHTML = '<div class="error-message"><strong>Error:</strong> ' + msg + '</div>';
}

// ============ DASHBOARD ============
async function loadDashboard(container) {
    var metrics = await fetchAPI('/metrics');
    if (!metrics || metrics.error) {
        showError(container, (metrics && metrics.error) ? metrics.error : 'No se pudieron cargar las metricas');
        return;
    }
    document.getElementById('hostname').textContent = metrics.hostname || 'Unknown';
    document.getElementById('uptime').textContent = 'Uptime: ' + formatUptime(metrics.uptime);
    container.innerHTML = '<div class="dashboard-grid">' +
        '<div class="metric-card"><h3>CPU</h3><div class="metric-value">' + metrics.cpu.usage.toFixed(1) + '%</div>' +
        '<div class="metric-bar"><div class="metric-bar-fill ' + getBarClass(metrics.cpu.usage) + '" style="width:' + metrics.cpu.usage + '%"></div></div>' +
        '<div class="metric-detail">' + metrics.cpu.cores + ' cores - ' + metrics.cpu.model_name + '</div></div>' +
        '<div class="metric-card"><h3>RAM</h3><div class="metric-value">' + metrics.ram.usage.toFixed(1) + '%</div>' +
        '<div class="metric-bar"><div class="metric-bar-fill ' + getBarClass(metrics.ram.usage) + '" style="width:' + metrics.ram.usage + '%"></div></div>' +
        '<div class="metric-detail">' + formatBytes(metrics.ram.used) + ' / ' + formatBytes(metrics.ram.total) + '</div></div>' +
        '<div class="metric-card"><h3>Disco</h3><div class="metric-value">' + metrics.disk.usage.toFixed(1) + '%</div>' +
        '<div class="metric-bar"><div class="metric-bar-fill ' + getBarClass(metrics.disk.usage) + '" style="width:' + metrics.disk.usage + '%"></div></div>' +
        '<div class="metric-detail">' + formatBytes(metrics.disk.used) + ' / ' + formatBytes(metrics.disk.total) + '</div></div>' +
        '<div class="metric-card"><h3>Red</h3><div class="metric-value">' + formatBytes(metrics.network.bytes_sent) + '</div>' +
        '<div class="metric-detail">Recibido: ' + formatBytes(metrics.network.bytes_recv) + '</div>' +
        '<div class="metric-detail">Enviado: ' + formatBytes(metrics.network.bytes_sent) + '</div></div></div>' +
        '<div class="card"><div class="card-header"><h2 class="card-title">Info del Sistema</h2></div>' +
        '<div class="info-grid"><div><strong>Hostname:</strong> ' + metrics.hostname + '</div>' +
        '<div><strong>OS:</strong> ' + metrics.os + '</div>' +
        '<div><strong>Kernel:</strong> ' + metrics.kernel + '</div>' +
        '<div><strong>Load Avg:</strong> ' + (metrics.load_avg[0]||0).toFixed(2) + ' / ' + (metrics.load_avg[1]||0).toFixed(2) + ' / ' + (metrics.load_avg[2]||0).toFixed(2) + '</div></div></div>';
}

// ============ MONITORING ============
async function loadMonitoring(container) {
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Monitoreo en Tiempo Real</h2></div></div>' +
        '<div class="card"><div class="card-header"><h2 class="card-title">Metricas Actuales</h2></div><div id="monitoringMetrics"><div class="loading">Cargando...</div></div></div>';
    await updateMonitoring();
    metricsInterval = setInterval(updateMonitoring, 3000);
}

async function updateMonitoring() {
    var metrics = await fetchAPI('/metrics');
    if (!metrics || metrics.error) return;
    var el = document.getElementById('monitoringMetrics');
    if (!el) return;
    el.innerHTML = '<div class="info-grid"><div><strong>CPU:</strong> ' + metrics.cpu.usage.toFixed(1) + '%</div>' +
        '<div><strong>RAM:</strong> ' + metrics.ram.usage.toFixed(1) + '%</div>' +
        '<div><strong>Disco:</strong> ' + metrics.disk.usage.toFixed(1) + '%</div>' +
        '<div><strong>Load:</strong> ' + (metrics.load_avg[0]||0).toFixed(2) + '</div></div>';
}

// ============ SERVICES ============
async function loadServices(container) {
    var data = await fetchAPI('/services');
    if (!data) { showError(container, 'No se pudieron cargar los servicios'); return; }
    var services = Array.isArray(data) ? data : [];
    var rows = '';
    services.forEach(function(s) {
        var sc = s.active_state === 'active' ? 'running' : 'stopped';
        var st = s.active_state === 'active' ? 'Activo' : 'Inactivo';
        var btns = s.active_state === 'active' ?
            '<button class="btn btn-danger btn-small" onclick="controlService(\'' + s.name + '\', \'stop\')">Detener</button> <button class="btn btn-warning btn-small" onclick="controlService(\'' + s.name + '\', \'restart\')">Reiniciar</button>' :
            '<button class="btn btn-success btn-small" onclick="controlService(\'' + s.name + '\', \'start\')">Iniciar</button>';
        rows += '<tr><td>' + s.name + '</td><td><span class="status-badge ' + sc + '">' + st + '</span></td><td>' + (s.description || 'N/A') + '</td><td class="btn-group-small">' + btns + '</td></tr>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Servicios del Sistema</h2></div>' +
        '<table class="table"><thead><tr><th>Nombre</th><th>Estado</th><th>Descripcion</th><th>Acciones</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
}

async function controlService(name, action) {
    var res = await fetchAPI('/services/' + name + '/' + action, { method: 'POST' });
    if (res && res.status) loadPage('services');
}

// ============ USERS ============
async function loadUsers(container) {
    var data = await fetchAPI('/users');
    if (!data) { showError(container, 'No se pudieron cargar los usuarios'); return; }
    var users = Array.isArray(data) ? data : [];
    var rows = '';
    users.forEach(function(u) {
        rows += '<tr><td>' + u.username + '</td><td>' + u.group_id + '</td><td>' + u.shell + '</td><td>' + u.home_dir + '</td></tr>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Usuarios SSH</h2></div>' +
        '<table class="table"><thead><tr><th>Usuario</th><th>UID</th><th>Shell</th><th>Home</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
}

// ============ FILES ============
var currentPath = '/home';

async function loadFiles(container, path) {
    if (path) currentPath = path;
    var data = await fetchAPI('/files?path=' + encodeURIComponent(currentPath));
    if (!data || !Array.isArray(data)) { showError(container, 'No se pudieron cargar los archivos'); return; }
    var rows = '';
    data.forEach(function(f) {
        var icon = f.is_dir ? '&#128193;' : '&#128196;';
        var onclick = f.is_dir ? 'loadFiles(document.getElementById(\"contentArea\"), \"' + f.path + '\")' : 'viewFile(\"' + f.path + '\")';
        rows += '<tr><td class="clickable" onclick="' + onclick + '">' + icon + ' ' + f.name + '</td>' +
            '<td>' + (f.is_dir ? '-' : formatBytes(f.size)) + '</td>' +
            '<td>' + f.mode + '</td><td>' + (f.mod_time || '') + '</td>' +
            '<td><button class="btn btn-danger btn-small" onclick="deleteFile(\"' + f.path + '\")">X</button></td></tr>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Archivos: ' + currentPath + '</h2>' +
        '<div><button class="btn btn-primary btn-small" onclick="createDirectory()">+ Dir</button> ' +
        '<button class="btn btn-primary btn-small" onclick="uploadFile()">Subir</button></div></div>' +
        '<table class="table"><thead><tr><th>Nombre</th><th>Tamano</th><th>Permisos</th><th>Modificado</th><th>Acciones</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
}

// ============ LOGS ============
async function loadLogs(container) {
    var data = await fetchAPI('/logs?lines=100');
    if (!data) { showError(container, 'No se pudieron cargar los logs'); return; }
    var logLines = '';
    var logs = Array.isArray(data) ? data : (data.entries || data.items || []);
    logs.forEach(function(e) {
        logLines += '<div class="log-line"><span class="log-time">' + (e.timestamp || '') + '</span> ' + (e.message || e.content || '') + '</div>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Logs del Sistema</h2>' +
        '<button class="btn btn-primary btn-small" onclick="loadLogs(document.getElementById(\"contentArea\"))">Actualizar</button></div>' +
        '<div class="log-container">' + (logLines || '<div class="loading">Sin logs disponibles</div>') + '</div></div>';
}

// ============ FIREWALL ============
async function loadFirewall(container) {
    var data = await fetchAPI('/firewall/rules');
    if (data && data.error) {
        container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Firewall (iptables)</h2></div>' +
            '<div class="error-message"><strong>Error:</strong> ' + data.error + '</div></div>';
        return;
    }
    var rules = Array.isArray(data) ? data : [];
    var rows = '';
    rules.forEach(function(r, i) {
        rows += '<tr><td>' + (r.chain||'N/A') + '</td><td>' + (r.target||'N/A') + '</td><td>' + (r.protocol||'all') + '</td><td>' + (r.source||'any') + '</td>' +
            '<td><button class="btn btn-danger btn-small" onclick="deleteFirewallRule(' + i + ')">X</button></td></tr>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Firewall (iptables)</h2>' +
        '<button class="btn btn-primary btn-small" onclick="addFirewallRule()">+ Regla</button></div>' +
        '<table class="table"><thead><tr><th>Chain</th><th>Target</th><th>Proto</th><th>Source</th><th>Acciones</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
}

// ============ BACKUPS ============
async function loadBackups(container) {
    var data = await fetchAPI('/backups');
    if (!data) { showError(container, 'No se pudieron cargar los backups'); return; }
    var backups = Array.isArray(data) ? data : [];
    var rows = '';
    backups.forEach(function(b) {
        rows += '<tr><td>' + b.name + '</td><td>' + formatBytes(b.size) + '</td><td>' + (b.created_at||'N/A') + '</td><td>' + (b.status||'N/A') + '</td>' +
            '<td><button class="btn btn-primary btn-small" onclick="restoreBackup(' + b.id + ')">Restaurar</button> ' +
            '<button class="btn btn-danger btn-small" onclick="deleteBackup(' + b.id + ')">X</button></td></tr>';
    });
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Backups</h2>' +
        '<button class="btn btn-primary" onclick="createBackup()">+ Crear Backup</button></div>' +
        '<table class="table"><thead><tr><th>Nombre</th><th>Tamano</th><th>Fecha</th><th>Estado</th><th>Acciones</th></tr></thead><tbody>' + rows + '</tbody></table></div>';
}

// ============ TERMINAL ============
var currentShell = '';

function loadTerminal(container) {
    currentShell = '';
    container.innerHTML = '<div class="card"><div class="card-header"><h2 class="card-title">Terminal</h2>' +
        '<button class="btn btn-primary btn-small" onclick="connectTerminal()">Conectar</button></div>' +
        '<div class="log-container" id="terminal"></div></div>';
    connectTerminal();
}

function connectTerminal() {
    if (wsTerminal) wsTerminal.close();
    var termContainer = document.getElementById('terminal');
    if (!termContainer) return;
    if (xtermInstance) { xtermInstance.dispose(); xtermInstance = null; }
    xtermInstance = new Terminal({
        theme: { background: '#000000', foreground: '#e0e0e0', cursor: '#00ff41', selectionBackground: '#264f78' },
        fontFamily: '"Fira Code", "Cascadia Code", monospace', fontSize: 14, cursorBlink: true
    });
    fitAddon = new FitAddon.FitAddon();
    xtermInstance.loadAddon(fitAddon);
    xtermInstance.open(termContainer);
    fitAddon.fit();
    xtermInstance.focus();
    var protocol = location.protocol === 'https:' ? 'wss:' : 'ws:';
    wsTerminal = new WebSocket(protocol + '//' + location.host + '/api/terminal/ws?token=' + encodeURIComponent(authToken));
    wsTerminal.onopen = function() {
        wsTerminal.send(JSON.stringify({ type: 'resize', data: JSON.stringify({ cols: xtermInstance.cols, rows: xtermInstance.rows }) }));
    };
    wsTerminal.onmessage = function(event) {
        try {
            var msg = JSON.parse(event.data);
            if (msg.type === 'shell') {
                currentShell = msg.data;
                var title = document.querySelector('.card-title');
                if (title) title.textContent = 'Terminal — ' + currentUser + '@vps — ' + currentShell;
                return;
            }
            if (msg.type === 'output' || msg.type === 'exit') xtermInstance.write(msg.data);
        } catch(e) { xtermInstance.write(event.data); }
    };
    wsTerminal.onclose = function() { xtermInstance.write('\r\n\x1b[31mConexion cerrada\x1b[0m\r\n'); };
    xtermInstance.onData(function(data) {
        if (wsTerminal && wsTerminal.readyState === WebSocket.OPEN) wsTerminal.send(JSON.stringify({ type: 'input', data: data }));
    });
    xtermInstance.onResize(function(size) {
        if (wsTerminal && wsTerminal.readyState === WebSocket.OPEN) wsTerminal.send(JSON.stringify({ type: 'resize', data: JSON.stringify({ cols: size.cols, rows: size.rows }) }));
    });
}

// ============ UTILITY ACTIONS ============
async function viewFile(path) {
    var data = await fetchAPI('/files/content?path=' + encodeURIComponent(path));
    if (data && data.content) alert('Contenido de ' + path + ':\n\n' + data.content.substring(0, 2000));
}

async function deleteFile(path) {
    if (!confirm('Eliminar ' + path + '?')) return;
    await fetchAPI('/files/delete', { method: 'DELETE', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ path: path }) });
    loadPage('files');
}

function createDirectory() {
    var name = prompt('Nombre del directorio:');
    if (!name) return;
    fetchAPI('/files/mkdir', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ path: currentPath + '/' + name }) }).then(function() { loadPage('files'); });
}

function uploadFile() {
    var input = document.createElement('input');
    input.type = 'file';
    input.onchange = async function() {
        var file = input.files[0];
        if (!file) return;
        var formData = new FormData();
        formData.append('file', file);
        formData.append('path', currentPath);
        await fetch(API_BASE + '/files/upload', { method: 'POST', headers: { 'Authorization': 'Bearer ' + authToken }, body: formData });
        loadPage('files');
    };
    input.click();
}

async function createBackup() {
    if (!confirm('Crear un backup del sistema?')) return;
    await fetchAPI('/backups/create', { method: 'POST' });
    loadPage('backups');
}

async function restoreBackup(id) {
    if (!confirm('Restaurar este backup?')) return;
    await fetchAPI('/backups/' + id + '/restore', { method: 'POST' });
}

async function deleteBackup(id) {
    if (!confirm('Eliminar este backup?')) return;
    await fetchAPI('/backups/' + id, { method: 'DELETE' });
    loadPage('backups');
}

async function deleteFirewallRule(index) {
    await fetchAPI('/firewall/rules/' + index, { method: 'DELETE' });
    loadPage('firewall');
}

function addFirewallRule() {
    var rule = prompt('Regla iptables (ej: -A INPUT -p tcp --dport 80 -j ACCEPT):');
    if (!rule) return;
    fetchAPI('/firewall/rules', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ rule: rule }) }).then(function() { loadPage('firewall'); });
}
