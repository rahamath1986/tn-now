package admin

import "fmt"

const sharedCMSHeadStyles = `
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<style>
  :root {
    --bg: #0b1120;
    --panel: #111827;
    --card: #1e293b;
    --border: rgba(148,163,184,0.18);
    --text: #f1f5f9;
    --muted: #94a3b8;
    --accent: #38bdf8;
    --green: #22c55e;
    --amber: #f59e0b;
    --red: #ef4444;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    background: var(--bg);
    color: var(--text);
    min-height: 100vh;
  }
  .topbar {
    display: flex; align-items: center; justify-content: space-between;
    padding: 14px 24px; background: var(--panel);
    border-bottom: 1px solid var(--border); position: sticky; top: 0; z-index: 20;
  }
  .brand { display: flex; align-items: center; gap: 12px; font-weight: 800; font-size: 17px; }
  .brand span { color: var(--amber); }
  .nav-links { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .nav-links a {
    color: var(--muted); text-decoration: none; font-size: 13px; font-weight: 600;
    padding: 7px 12px; border-radius: 8px; border: 1px solid transparent;
  }
  .nav-links a:hover, .nav-links a.active {
    color: #fff; background: rgba(56,189,248,0.14); border-color: rgba(56,189,248,0.35);
  }
  .wrap { max-width: 1260px; margin: 0 auto; padding: 24px; }
  h1 { font-size: 24px; font-weight: 800; margin-bottom: 6px; }
  .subtitle { color: var(--muted); font-size: 14px; margin-bottom: 22px; }
  .grid-3 { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 16px; margin-bottom: 24px; }
  .grid-2 { display: grid; grid-template-columns: 1.25fr 0.9fr; gap: 20px; align-items: start; }
  @media (max-width: 960px) { .grid-2 { grid-template-columns: 1fr; } }
  .card {
    background: var(--panel); border: 1px solid var(--border);
    border-radius: 14px; padding: 20px; margin-bottom: 20px;
  }
  .card h2 { font-size: 16px; font-weight: 700; margin-bottom: 14px; color: #fff; }
  .role-badge {
    display: inline-block; padding: 3px 10px; border-radius: 999px;
    font-size: 11px; font-weight: 800; text-transform: uppercase; letter-spacing: 0.4px;
  }
  .role-admin { background: rgba(239,68,68,0.2); color: #fca5a5; border: 1px solid rgba(239,68,68,0.35); }
  .role-reviewer { background: rgba(56,189,248,0.2); color: #7dd3fc; border: 1px solid rgba(56,189,248,0.35); }
  .role-reporter { background: rgba(34,197,94,0.2); color: #86efac; border: 1px solid rgba(34,197,94,0.35); }
  .perm-list { list-style: none; margin-top: 10px; font-size: 13px; line-height: 1.85; color: #cbd5e1; }
  .form-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; }
  label { display: block; font-size: 12px; color: var(--muted); font-weight: 600; margin-bottom: 5px; }
  input, select {
    width: 100%; padding: 10px 12px; border-radius: 8px;
    border: 1px solid var(--border); background: #0f172a; color: #fff; font-size: 13.5px;
  }
  input:focus, select:focus { outline: none; border-color: var(--accent); }
  .btn {
    display: inline-flex; align-items: center; justify-content: center; gap: 6px;
    padding: 10px 16px; border-radius: 8px; border: none; cursor: pointer;
    font-weight: 700; font-size: 13px; background: var(--accent); color: #0b1120;
  }
  .btn-secondary { background: var(--card); color: #e2e8f0; border: 1px solid var(--border); }
  .btn-danger { background: rgba(239,68,68,0.18); color: #fca5a5; border: 1px solid rgba(239,68,68,0.35); }
  .btn-sm { padding: 6px 10px; font-size: 12px; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { text-align: left; padding: 11px 10px; border-bottom: 1px solid var(--border); vertical-align: middle; }
  th { color: var(--muted); font-weight: 700; font-size: 11.5px; text-transform: uppercase; }
  .toast {
    position: fixed; bottom: 20px; right: 20px; background: #1e293b; color: #fff;
    border: 1px solid var(--accent); padding: 12px 18px; border-radius: 10px;
    font-size: 13px; font-weight: 600; display: none; z-index: 99;
  }
  .phone-frame {
    width: 280px; margin: 0 auto; background: #020617; border: 6px solid #334155;
    border-radius: 28px; padding: 12px; box-shadow: 0 20px 50px rgba(0,0,0,0.5);
  }
  .phone-slot {
    border-radius: 10px; padding: 8px 10px; margin-bottom: 8px; font-size: 11.5px;
    background: #1e293b; color: #cbd5e1; border: 1px solid var(--border);
  }
  .ad-preview-card {
    border-radius: 12px; overflow: hidden; background: #0f172a;
    border: 2px solid var(--amber); margin-bottom: 8px; position: relative;
  }
  .ad-preview-card img { width: 100%; display: block; object-fit: cover; }
  .ad-badge {
    position: absolute; top: 8px; left: 8px; background: rgba(0,0,0,0.75);
    color: #fbbf24; font-size: 9px; font-weight: 800; padding: 3px 6px; border-radius: 4px;
    letter-spacing: 0.6px;
  }
  .ad-preview-footer { padding: 10px; background: #111827; }
</style>
`

func RenderRolesManagementPage(username, role string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<title>TN24 CMS — Roles & User Rights</title>
%s
</head>
<body>
  <header class="topbar">
    <div class="brand"><span>TN24</span> CMS • Roles &amp; Rights</div>
    <nav class="nav-links">
      <a href="/admin">Dashboard</a>
      <a href="/admin/roles" class="active">Users &amp; Roles</a>
      <a href="/admin/ads">In-Feed Ads</a>
      <span class="role-badge role-%s">%s (%s)</span>
      <a href="/admin/logout">Logout</a>
    </nav>
  </header>

  <main class="wrap">
    <h1>User Access Levels &amp; Rights</h1>
    <p class="subtitle">Manage separate permissions for <strong>Admin</strong>, <strong>Reviewer</strong>, and <strong>Reporter</strong> accounts.</p>

    <div class="grid-3">
      <div class="card">
        <span class="role-badge role-admin">Admin</span>
        <ul class="perm-list">
          <li>✅ Manage users, roles &amp; permissions</li>
          <li>✅ Approve, reject &amp; permanently delete content</li>
          <li>✅ Upload &amp; schedule in-feed mobile ads</li>
          <li>✅ Resolve reports, flagged comments &amp; settings</li>
          <li>✅ Manage cron sources &amp; publish stories</li>
        </ul>
      </div>
      <div class="card">
        <span class="role-badge role-reviewer">Reviewer</span>
        <ul class="perm-list">
          <li>✅ Review, approve &amp; reject pending stories</li>
          <li>✅ Resolve reported stories &amp; hide flagged comments</li>
          <li>✅ View analytics &amp; active in-feed ads</li>
          <li>✅ Submit stories</li>
          <li>❌ Cannot manage users, ads, or system settings</li>
        </ul>
      </div>
      <div class="card">
        <span class="role-badge role-reporter">Reporter</span>
        <ul class="perm-list">
          <li>✅ Submit local stories (auto-queued as PENDING)</li>
          <li>✅ View submission status</li>
          <li>❌ Cannot approve or delete stories</li>
          <li>❌ Cannot manage ads, users, or settings</li>
        </ul>
      </div>
    </div>

    <div class="card">
      <h2>Add New CMS User</h2>
      <form id="create-user-form" class="form-grid">
        <div>
          <label>Username *</label>
          <input id="u-username" required placeholder="e.g. ravi_reporter" />
        </div>
        <div>
          <label>Display Name</label>
          <input id="u-name" placeholder="e.g. Ravi Kumar" />
        </div>
        <div>
          <label>Email</label>
          <input id="u-email" type="email" placeholder="ravi@tn24.in" />
        </div>
        <div>
          <label>Password (min 6) *</label>
          <input id="u-pass" type="password" required minlength="6" placeholder="••••••" />
        </div>
        <div>
          <label>Role Level *</label>
          <select id="u-role">
            <option value="reporter">Reporter</option>
            <option value="reviewer">Reviewer</option>
            <option value="admin">Admin</option>
          </select>
        </div>
        <div>
          <label>District</label>
          <input id="u-district" value="Tamil Nadu" />
        </div>
        <div style="display:flex;align-items:end;">
          <button type="submit" class="btn" style="width:100%%;">+ Create User</button>
        </div>
      </form>
    </div>

    <div class="card">
      <h2>Configured Users</h2>
      <div style="overflow-x:auto;">
        <table>
          <thead>
            <tr>
              <th>User</th>
              <th>Email</th>
              <th>District</th>
              <th>Role Level</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody id="users-tbody">
            <tr><td colspan="6" style="color:#94a3b8;">Loading users...</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  </main>

  <div id="toast" class="toast"></div>

<script>
function showToast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.style.display = 'block';
  setTimeout(() => { el.style.display = 'none'; }, 2800);
}

async function loadUsers() {
  const res = await fetch('/admin/api/users');
  const json = await res.json();
  const tbody = document.getElementById('users-tbody');
  const list = (json && json.data) || [];
  if (!list.length) {
    tbody.innerHTML = '<tr><td colspan="6" style="color:#94a3b8;">No extra CMS users added yet. Use the form above to add reporters or reviewers.</td></tr>';
    return;
  }
  tbody.innerHTML = list.map(u => {
    const opts = ['admin','reviewer','reporter'].map(r =>
      '<option value="'+r+'"'+(u.role===r?' selected':'')+'>'+r.toUpperCase()+'</option>'
    ).join('');
    return '<tr>' +
      '<td><strong>'+escapeHtml(u.displayName || u.username)+'</strong><br><small style="color:#94a3b8;">@'+escapeHtml(u.username)+'</small></td>' +
      '<td>'+escapeHtml(u.email || '-')+'</td>' +
      '<td>'+escapeHtml(u.district || 'Tamil Nadu')+'</td>' +
      '<td><select onchange="updateUser(\''+u.id+'\', this.value, '+u.isActive+', \''+escapeHtml(u.district)+'\')" style="width:130px;">'+opts+'</select></td>' +
      '<td><span class="role-badge '+(u.isActive?'role-reporter':'role-admin')+'">'+(u.isActive?'Active':'Disabled')+'</span></td>' +
      '<td>' +
        '<button class="btn btn-secondary btn-sm" onclick="updateUser(\''+u.id+'\',\''+u.role+'\','+(!u.isActive)+',\''+escapeHtml(u.district)+'\')">'+(u.isActive?'Disable':'Enable')+'</button> ' +
        '<button class="btn btn-danger btn-sm" onclick="deleteUser(\''+u.id+'\')">Delete</button>' +
      '</td>' +
    '</tr>';
  }).join('');
}

function escapeHtml(s) {
  return String(s||'').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
}

async function updateUser(id, role, isActive, district) {
  const res = await fetch('/admin/api/users/update', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({ id, role, isActive, district })
  });
  const json = await res.json();
  showToast(json.success ? 'Role updated to ' + role.toUpperCase() : (json.message || json.error || 'Update failed'));
  loadUsers();
}

async function deleteUser(id) {
  if (!confirm('Delete this user?')) return;
  const res = await fetch('/admin/api/users/delete?id='+encodeURIComponent(id), { method: 'DELETE' });
  const json = await res.json();
  showToast(json.success ? 'User deleted' : (json.message || 'Delete failed'));
  loadUsers();
}

document.getElementById('create-user-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const payload = {
    username: document.getElementById('u-username').value.trim(),
    displayName: document.getElementById('u-name').value.trim(),
    email: document.getElementById('u-email').value.trim(),
    password: document.getElementById('u-pass').value,
    role: document.getElementById('u-role').value,
    district: document.getElementById('u-district').value.trim()
  };
  const res = await fetch('/admin/api/users', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(payload)
  });
  const json = await res.json();
  if (json.success) {
    e.target.reset();
    showToast('User created: ' + payload.username + ' (' + payload.role + ')');
    loadUsers();
  } else {
    showToast(json.message || json.error || 'Failed to create user');
  }
});

loadUsers();
</script>
</body>
</html>`, sharedCMSHeadStyles, role, username, role)
}

func RenderInFeedAdsPage(username, role string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<title>TN24 CMS — In-Feed Mobile Ads</title>
%s
</head>
<body>
  <header class="topbar">
    <div class="brand"><span>TN24</span> CMS • In-Feed Mobile Ads</div>
    <nav class="nav-links">
      <a href="/admin">Dashboard</a>
      <a href="/admin/roles">Users &amp; Roles</a>
      <a href="/admin/ads" class="active">In-Feed Ads</a>
      <span class="role-badge role-%s">%s (%s)</span>
      <a href="/admin/logout">Logout</a>
    </nav>
  </header>

  <main class="wrap">
    <h1>In-Feed Post Ads (Mobile Swipe Feed)</h1>
    <p class="subtitle">Upload an ad creative with exact mobile dimensions and set the swipe position (for example: <strong>After 2 posts</strong>).</p>

    <div class="grid-2">
      <div class="card">
        <h2>Create / Schedule Mobile Ad Card</h2>
        <form id="ad-form" style="display:flex;flex-direction:column;gap:14px;">
          <div class="form-grid">
            <div>
              <label>Ad Title / Headline *</label>
              <input id="ad-title" required placeholder="e.g. Grand Opening Offer - Madurai" oninput="updatePreview()" />
            </div>
            <div>
              <label>Advertiser Name</label>
              <input id="ad-advertiser" value="Sponsored" oninput="updatePreview()" />
            </div>
          </div>

          <div class="form-grid">
            <div>
              <label>Upload Ad Image (auto-detects W×H)</label>
              <input id="ad-file" type="file" accept="image/*" onchange="uploadAdImage(this)" />
            </div>
            <div>
              <label>Or Image URL *</label>
              <input id="ad-url" required placeholder="/uploads/ads/... or https://..." oninput="updatePreview()" />
            </div>
          </div>

          <div class="form-grid">
            <div>
              <label>Dimension Preset</label>
              <select id="ad-preset" onchange="applyPreset(this.value)">
                <option value="full_post">Full Post Card (1080 × 1920)</option>
                <option value="portrait_9_16">Portrait Story (1080 × 1920)</option>
                <option value="card_4_5">Feed Card 4:5 (1080 × 1350)</option>
                <option value="square_1_1">Square 1:1 (1080 × 1080)</option>
                <option value="banner_16_9">Landscape 16:9 (1280 × 720)</option>
                <option value="custom">Custom Dimensions</option>
              </select>
            </div>
            <div>
              <label>Width (px)</label>
              <input id="ad-width" type="number" value="1080" min="100" oninput="updatePreview()" />
            </div>
            <div>
              <label>Height (px)</label>
              <input id="ad-height" type="number" value="1920" min="100" oninput="updatePreview()" />
            </div>
          </div>

          <div class="form-grid">
            <div>
              <label>Show After N Posts (Swipe Position) *</label>
              <input id="ad-pos" type="number" value="2" min="1" max="50" required oninput="updatePreview()" />
            </div>
            <div>
              <label>Repeat Every N Posts (0 = once)</label>
              <input id="ad-repeat" type="number" value="0" min="0" max="50" />
            </div>
            <div>
              <label>District Filter (blank = All TN)</label>
              <input id="ad-district" placeholder="e.g. Madurai" />
            </div>
          </div>

          <div class="form-grid">
            <div>
              <label>Target URL (Click action)</label>
              <input id="ad-target" placeholder="https://example.com" />
            </div>
            <div>
              <label>Button Label (CTA)</label>
              <input id="ad-cta" value="Learn More" oninput="updatePreview()" />
            </div>
          </div>

          <button type="submit" class="btn">Publish In-Feed Ad</button>
        </form>
      </div>

      <div class="card">
        <h2>Live Mobile Swipe Preview</h2>
        <div class="phone-frame" id="phone-preview">
          <div id="preview-slots"></div>
        </div>
        <p id="preview-caption" style="text-align:center;font-size:12px;color:#94a3b8;margin-top:12px;"></p>
      </div>
    </div>

    <div class="card">
      <h2>Scheduled In-Feed Ads</h2>
      <div style="overflow-x:auto;">
        <table>
          <thead>
            <tr>
              <th>Preview</th>
              <th>Title / Advertiser</th>
              <th>Dimensions</th>
              <th>Swipe Position</th>
              <th>Stats</th>
              <th>Status</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody id="ads-tbody">
            <tr><td colspan="7" style="color:#94a3b8;">Loading ads...</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  </main>

  <div id="toast" class="toast"></div>

<script>
const PRESETS = {
  full_post: [1080, 1920],
  portrait_9_16: [1080, 1920],
  card_4_5: [1080, 1350],
  square_1_1: [1080, 1080],
  banner_16_9: [1280, 720]
};

function showToast(msg) {
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.style.display = 'block';
  setTimeout(() => { el.style.display = 'none'; }, 3000);
}

function escapeHtml(s) {
  return String(s||'').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
}

function applyPreset(val) {
  if (PRESETS[val]) {
    document.getElementById('ad-width').value = PRESETS[val][0];
    document.getElementById('ad-height').value = PRESETS[val][1];
    updatePreview();
  }
}

async function uploadAdImage(input) {
  const file = input.files && input.files[0];
  if (!file) return;

  // Read natural pixel dimensions right in the browser
  const localUrl = URL.createObjectURL(file);
  const probe = new Image();
  probe.onload = () => {
    document.getElementById('ad-width').value = probe.naturalWidth;
    document.getElementById('ad-height').value = probe.naturalHeight;
    document.getElementById('ad-preset').value = 'custom';
    updatePreview();
    URL.revokeObjectURL(localUrl);
  };
  probe.src = localUrl;

  const fd = new FormData();
  fd.append('image', file);
  showToast('Uploading image...');
  const res = await fetch('/admin/api/ads/upload', { method: 'POST', body: fd });
  const json = await res.json();
  if (json.success && json.data && json.data.imageUrl) {
    document.getElementById('ad-url').value = json.data.imageUrl;
    updatePreview();
    showToast('Image uploaded! Dimensions detected.');
  } else {
    showToast(json.message || json.error || 'Upload failed');
  }
}

function updatePreview() {
  const title = document.getElementById('ad-title').value || 'Your Sponsored Ad Headline';
  const adv = document.getElementById('ad-advertiser').value || 'Sponsored';
  const url = document.getElementById('ad-url').value.trim();
  const w = Math.max(100, parseInt(document.getElementById('ad-width').value || '1080', 10));
  const h = Math.max(100, parseInt(document.getElementById('ad-height').value || '1920', 10));
  const pos = Math.max(1, parseInt(document.getElementById('ad-pos').value || '2', 10));
  const cta = document.getElementById('ad-cta').value || 'Learn More';

  const ratioH = Math.min(220, Math.max(90, Math.round(240 * (h / w))));
  const imgHtml = url
    ? '<img src="'+escapeHtml(url)+'" style="height:'+ratioH+'px;" onerror="this.style.display=\'none\'" />'
    : '<div style="height:'+ratioH+'px;display:flex;align-items:center;justify-content:center;background:linear-gradient(135deg,#0f172a,#1d4ed8);color:#fff;font-size:12px;font-weight:700;">'+w+' × '+h+' px</div>';

  const adHtml = '<div class="ad-preview-card">' +
    '<span class="ad-badge">SPONSORED • '+escapeHtml(adv)+'</span>' +
    imgHtml +
    '<div class="ad-preview-footer">' +
      '<div style="font-size:12px;font-weight:700;color:#fff;margin-bottom:6px;">'+escapeHtml(title)+'</div>' +
      '<div style="display:inline-block;background:#38bdf8;color:#0b1120;font-size:10px;font-weight:800;padding:4px 10px;border-radius:6px;">'+escapeHtml(cta)+'</div>' +
    '</div></div>';

  const slots = [];
  const totalPosts = Math.max(pos + 1, 3);
  for (let i = 1; i <= totalPosts; i++) {
    slots.push('<div class="phone-slot">📰 News Post #'+i+'</div>');
    if (i === pos) slots.push(adHtml);
  }
  document.getElementById('preview-slots').innerHTML = slots.join('');
  document.getElementById('preview-caption').textContent =
    'Appears after swiping '+pos+' post'+(pos>1?'s':'')+' • Aspect '+w+'×'+h+' px';
}

async function loadAds() {
  const res = await fetch('/admin/api/ads');
  const json = await res.json();
  const tbody = document.getElementById('ads-tbody');
  const list = (json && json.data) || [];
  if (!list.length) {
    tbody.innerHTML = '<tr><td colspan="7" style="color:#94a3b8;">No in-feed ads created yet.</td></tr>';
    return;
  }
  tbody.innerHTML = list.map(ad =>
    '<tr>' +
      '<td><img src="'+escapeHtml(ad.imageUrl)+'" style="width:52px;height:64px;object-fit:cover;border-radius:6px;border:1px solid rgba(148,163,184,0.25);" /></td>' +
      '<td><strong>'+escapeHtml(ad.title)+'</strong><br><small style="color:#94a3b8;">'+escapeHtml(ad.advertiser)+(ad.districtFilter?' • '+escapeHtml(ad.districtFilter):' • All TN')+'</small></td>' +
      '<td>'+ad.imageWidth+' × '+ad.imageHeight+' px<br><small style="color:#94a3b8;">'+escapeHtml(ad.aspectPreset)+'</small></td>' +
      '<td><strong>After '+ad.insertAfterPosition+' post'+(ad.insertAfterPosition>1?'s':'')+'</strong>'+(ad.repeatEvery>0?'<br><small style="color:#38bdf8;">Repeat every '+ad.repeatEvery+'</small>':'')+'</td>' +
      '<td>'+ad.impressions+' views<br><small style="color:#22c55e;">'+ad.clicks+' clicks</small></td>' +
      '<td><span class="role-badge '+(ad.isActive?'role-reporter':'role-admin')+'">'+(ad.isActive?'Active':'Paused')+'</span></td>' +
      '<td>' +
        '<button class="btn btn-secondary btn-sm" onclick="toggleAd(\''+ad.id+'\','+(!ad.isActive)+')">'+(ad.isActive?'Pause':'Activate')+'</button> ' +
        '<button class="btn btn-danger btn-sm" onclick="deleteAd(\''+ad.id+'\')">Delete</button>' +
      '</td>' +
    '</tr>'
  ).join('');
}

async function toggleAd(id, isActive) {
  const res = await fetch('/admin/api/ads/update', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({ id, isActive })
  });
  const json = await res.json();
  showToast(json.success ? (isActive ? 'Ad activated' : 'Ad paused') : (json.error || json.message));
  loadAds();
}

async function deleteAd(id) {
  if (!confirm('Delete this in-feed ad?')) return;
  const res = await fetch('/admin/api/ads/delete?id='+encodeURIComponent(id), { method: 'DELETE' });
  const json = await res.json();
  showToast(json.success ? 'Ad deleted' : (json.error || json.message));
  loadAds();
}

document.getElementById('ad-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const payload = {
    title: document.getElementById('ad-title').value.trim(),
    advertiser: document.getElementById('ad-advertiser').value.trim(),
    imageUrl: document.getElementById('ad-url').value.trim(),
    imageWidth: parseInt(document.getElementById('ad-width').value || '1080', 10),
    imageHeight: parseInt(document.getElementById('ad-height').value || '1920', 10),
    aspectPreset: document.getElementById('ad-preset').value,
    insertAfterPosition: parseInt(document.getElementById('ad-pos').value || '2', 10),
    repeatEvery: parseInt(document.getElementById('ad-repeat').value || '0', 10),
    districtFilter: document.getElementById('ad-district').value.trim(),
    targetUrl: document.getElementById('ad-target').value.trim(),
    ctaLabel: document.getElementById('ad-cta').value.trim()
  };
  const res = await fetch('/admin/api/ads', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify(payload)
  });
  const json = await res.json();
  if (json.success) {
    e.target.reset();
    document.getElementById('ad-pos').value = '2';
    document.getElementById('ad-width').value = '1080';
    document.getElementById('ad-height').value = '1920';
    updatePreview();
    showToast('In-feed ad published!');
    loadAds();
  } else {
    showToast(json.message || json.error || 'Failed to publish ad');
  }
});

updatePreview();
loadAds();
</script>
</body>
</html>`, sharedCMSHeadStyles, role, username, role)
}
