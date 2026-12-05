<script>
  import { goto } from '$app/navigation';
  import { auth } from '$lib/auth.svelte.js';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';

  let email = $state('');
  let password = $state('');
  let rememberEmail = $state(false);
  let errorMessage = $state('');
  let isLoading = $state(false);
  let showPassword = $state(false);

  onMount(() => {
    const savedEmail = localStorage.getItem('siakad_remembered_email');
    if (savedEmail) {
      email = savedEmail;
      rememberEmail = true;
    }

    const errorMessages = {
      unregistered: 'Email Google Anda belum terdaftar sebagai pengguna sistem.',
      auth_failed: 'Gagal melakukan autentikasi dengan Google.',
      invalid_state: 'Gagal melakukan autentikasi dengan Google.',
      token_failed: 'Gagal membuat sesi setelah login Google.',
      guru_missing: 'Profil guru untuk akun ini tidak ditemukan atau sudah dihapus. Hubungi admin sekolah.',
      guru_deleted: 'Akun guru Anda berada di Bak Sampah / telah dinonaktifkan. Hubungi admin untuk memulihkan.',
      guru_inactive: 'Akun guru Anda sedang nonaktif. Hubungi admin sekolah.',
      server_error: 'Terjadi kesalahan server saat memverifikasi akun Anda.'
    };
    const errorParam = $page.url.searchParams.get('error');
    if (errorParam && errorMessages[errorParam]) {
      errorMessage = errorMessages[errorParam];
    }
  });

  async function handleLogin() {
    isLoading = true;
    errorMessage = '';

    try {
      const response = await fetch(
        `${import.meta.env.VITE_API_URL || 'http://localhost:8080'}/api/login`,
        {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ email, password })
        }
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.message || 'Gagal login');
      }

      if (rememberEmail && email.trim()) {
        localStorage.setItem('siakad_remembered_email', email.trim());
      } else {
        localStorage.removeItem('siakad_remembered_email');
      }

      auth.loggedInUser = data.role;
      auth.role = data.role;
      goto('/');
    } catch (error) {
      errorMessage = error.message || 'Tidak dapat terhubung ke server.';
    } finally {
      isLoading = false;
    }
  }
</script>

<div class="app-container">
  <!-- LEFT/TOP PANEL: Brand Section -->
  <div class="brand-panel">
    <div class="welcome-text">Selamat Datang di</div>

    <div class="logo-container">
      <div class="logo-circle">
        <img src="/logo.webp" alt="Logo Yayasan Imam Nawawi" class="logo-image" />
      </div>
    </div>

    <div class="brand-desc">
      Sistem Informasi Yayasan Terpadu. Portal untuk manajemen akademik, keuangan, presensi, dan
      e-rapor.
    </div>

    <div class="brand-footer">
      <span class="footer-text"
        >Powered by <br class="mobile-break" /><strong>Yayasan Imam Nawawi Palangka Raya</strong
        ></span
      >
    </div>

    <div class="cloud-divider"></div>
  </div>

  <!-- RIGHT/BOTTOM PANEL: Form Section -->
  <div class="form-panel">
    <h1 class="form-title">Masuk ke akun Anda</h1>

    {#if errorMessage}
      <div class="error-alert" role="alert">{errorMessage}</div>
    {/if}

    <form
      onsubmit={(e) => {
        e.preventDefault();
        handleLogin();
      }}
    >
      <div class="form-group">
        <label class="form-label" for="email">Alamat Email</label>
        <div class="input-wrapper">
          <input
            type="email"
            id="email"
            class="form-input"
            bind:value={email}
            placeholder="Masukkan email Anda"
            autocomplete="email"
            required
            disabled={isLoading}
          />
        </div>
      </div>

      <div class="form-group">
        <label class="form-label" for="password">Kata Sandi</label>
        <div class="input-wrapper">
          <input
            type={showPassword ? 'text' : 'password'}
            id="password"
            class="form-input"
            bind:value={password}
            placeholder="Masukkan kata sandi"
            autocomplete="current-password"
            required
            disabled={isLoading}
          />
          <button
            type="button"
            class="toggle-password-btn"
            onclick={() => (showPassword = !showPassword)}
            disabled={isLoading}
            aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
          >
            {#if showPassword}
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
                ><path
                  d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"
                ></path><line x1="1" y1="1" x2="23" y2="23"></line></svg
              >
            {:else}
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
                ><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"></path><circle
                  cx="12"
                  cy="12"
                  r="3"
                ></circle></svg
              >
            {/if}
          </button>
        </div>
      </div>

      <div class="terms-group">
        <input
          type="checkbox"
          id="rememberMe"
          class="custom-checkbox"
          bind:checked={rememberEmail}
          disabled={isLoading}
        />
        <label for="rememberMe" class="terms-text">Ingat email di perangkat ini</label>
      </div>

      <div class="button-group">
        <button type="submit" class="btn btn-primary" disabled={isLoading}>
          {#if isLoading}
            Memproses...
          {:else}
            Masuk
          {/if}
        </button>
      </div>

      <div class="divider">
        <span>Atau</span>
      </div>

      <div class="button-group">
        <a
          href="{import.meta.env.VITE_API_URL || 'http://localhost:8080'}/api/auth/google/login"
          class="btn btn-google"
        >
          <svg class="google-icon" viewBox="0 0 24 24" aria-hidden="true">
            <path
              d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"
              fill="#4285F4"
            />
            <path
              d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"
              fill="#34A853"
            />
            <path
              d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"
              fill="#FBBC05"
            />
            <path
              d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"
              fill="#EA4335"
            />
          </svg>
          Masuk dengan Google
        </a>
      </div>
    </form>
  </div>
</div>

<style>
  .app-container {
    background: #ffffff;
    border-radius: 20px;
    box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1);
    overflow-x: hidden;
    display: flex;
    width: 100%;
    max-width: 900px;
    min-height: 100vh;
    position: relative;
  }

  .brand-panel {
    background: white;
    color: #334155;
    padding: 40px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: space-between;
    position: relative;
    z-index: 4;
    width: 45%;
  }

  .welcome-text {
    font-size: 1.2rem;
    font-weight: 500;
    margin-top: 20px;
    color: #475569;
  }

  .logo-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    margin: 40px 0;
  }

  .logo-circle {
    display: flex;
    justify-content: center;
    align-items: center;
    margin-bottom: 25px;
  }

  .logo-image {
    width: 240px;
    height: 240px;
    object-fit: contain;
  }

  .brand-desc {
    font-size: 0.88rem;
    text-align: center;
    line-height: 1.6;
    color: #475569;
    max-width: 280px;
    margin-bottom: 40px;
  }

  .brand-footer {
    font-size: 0.65rem;
    text-transform: uppercase;
    letter-spacing: 1.5px;
    color: #64748b;
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .footer-text {
    text-align: center;
    line-height: 1.6;
  }

  .mobile-break {
    display: none;
  }

  .brand-footer strong {
    color: #15803d;
    font-weight: 700;
  }

  .cloud-divider {
    position: absolute;
    z-index: 2;
    pointer-events: none;
  }

  .form-panel {
    background: #16a34a;
    color: white;
    padding: 50px;
    width: 55%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    position: relative;
    z-index: 3;
  }

  .form-title {
    color: white;
    font-size: 1.55rem;
    font-weight: 700;
    margin-bottom: 28px;
    text-align: left;
  }

  .error-alert {
    background-color: #fef2f2;
    color: #b91c1c;
    border: 1px solid #fecaca;
    padding: 10px 15px;
    border-radius: 8px;
    font-size: 0.875rem;
    font-weight: 500;
    margin-bottom: 20px;
    border-left: 4px solid #dc2626;
  }

  .form-group {
    margin-bottom: 22px;
    position: relative;
  }

  .form-label {
    display: block;
    font-size: 0.8rem;
    font-weight: 600;
    color: #ffffff;
    margin-bottom: 6px;
    letter-spacing: 0.3px;
  }

  .input-wrapper {
    position: relative;
  }

  .form-input {
    width: 100%;
    border: 2px solid transparent;
    border-radius: 10px;
    padding: 12px 46px 12px 14px;
    font-size: 0.92rem;
    color: #1e293b;
    background: white;
    box-shadow: 0 4px 10px rgba(0, 0, 0, 0.06);
    transition: box-shadow 0.2s, border-color 0.2s;
  }

  .form-input:focus-visible {
    outline: 2px solid #ffffff;
    outline-offset: 2px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.2);
  }

  .form-input::placeholder {
    color: #64748b;
  }

  .form-input:disabled {
    opacity: 0.75;
    background: #f8fafc;
    cursor: not-allowed;
  }

  .toggle-password-btn {
    position: absolute;
    right: 6px;
    top: 50%;
    transform: translateY(-50%);
    background: transparent;
    border: none;
    width: 36px;
    height: 36px;
    border-radius: 8px;
    cursor: pointer;
    color: #475569;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: color 0.2s, background 0.2s;
  }

  .toggle-password-btn:hover {
    color: #0f172a;
    background: #f1f5f9;
  }

  .toggle-password-btn:focus-visible {
    outline: 2px solid #16a34a;
    outline-offset: 1px;
  }

  .toggle-password-btn:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }

  .terms-group {
    display: flex;
    align-items: center;
    margin-top: 8px;
    margin-bottom: 24px;
  }

  .custom-checkbox {
    appearance: none;
    -webkit-appearance: none;
    width: 18px;
    height: 18px;
    background: rgba(255, 255, 255, 0.18);
    border: 1.5px solid #ffffff;
    border-radius: 5px;
    margin-right: 10px;
    cursor: pointer;
    position: relative;
    display: flex;
    justify-content: center;
    align-items: center;
    transition: all 0.2s;
    flex-shrink: 0;
  }

  .custom-checkbox:focus-visible {
    outline: 2px solid #ffffff;
    outline-offset: 2px;
  }

  .custom-checkbox:checked {
    background: white;
    border-color: white;
  }

  .custom-checkbox::after {
    content: '✓';
    color: #15803d;
    font-size: 13px;
    font-weight: bold;
    display: none;
  }

  .custom-checkbox:checked::after {
    display: block;
  }

  .terms-text {
    font-size: 0.85rem;
    color: #ffffff;
    cursor: pointer;
    font-weight: 500;
  }

  .button-group {
    display: flex;
    gap: 15px;
  }

  .btn {
    padding: 12px 35px;
    min-height: 44px;
    border-radius: 30px;
    font-size: 0.92rem;
    font-weight: 700;
    cursor: pointer;
    border: none;
    transition: all 0.2s;
    width: 100%;
    text-align: center;
  }

  .btn:focus-visible {
    outline: 2px solid #ffffff;
    outline-offset: 3px;
  }

  .btn:disabled {
    opacity: 0.7;
    cursor: not-allowed;
    transform: none !important;
    box-shadow: none !important;
  }

  .btn-primary {
    background: white;
    color: #15803d;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
  }

  .btn-primary:hover:not(:disabled) {
    box-shadow: 0 6px 20px rgba(0, 0, 0, 0.16);
    transform: translateY(-2px);
  }

  .divider {
    display: flex;
    align-items: center;
    text-align: center;
    margin: 1.25rem 0;
    color: rgba(255, 255, 255, 0.95);
    font-size: 0.85rem;
    font-weight: 600;
  }

  .divider::before,
  .divider::after {
    content: '';
    flex: 1;
    border-bottom: 1px solid rgba(255, 255, 255, 0.45);
  }

  .divider span {
    padding: 0 1rem;
  }

  .btn-google {
    background: #ffffff;
    color: #1e293b;
    border: 1px solid #cbd5e1;
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 0.75rem;
    font-weight: 600;
    text-decoration: none;
  }

  .btn-google:hover {
    background: #f8fafc;
    border-color: #94a3b8;
  }

  .google-icon {
    width: 1.25rem;
    height: 1.25rem;
  }

  @media (min-width: 769px) {
    .app-container {
      flex-direction: row;
      width: 100vw;
      min-height: 100vh;
      max-width: none;
      border-radius: 0;
      box-shadow: none;
    }

    .brand-panel {
      width: 45%;
      justify-content: center;
    }

    .form-panel {
      width: 55%;
      padding: 50px 10%;
    }

    .logo-container {
      margin: 60px 0;
    }

    .cloud-divider {
      top: 0;
      bottom: 0;
      right: -80px;
      width: 150px;
      height: 100%;
      background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 500' preserveAspectRatio='none'%3E%3Cpath fill='%23ffffff' opacity='0.2' d='M50,0 C20,50 40,100 10,150 C-20,200 30,250 0,300 C-30,350 20,400 0,450 C-20,500 50,500 50,500 L0,500 L0,0 Z'/%3E%3Cpath fill='%23ffffff' opacity='0.5' d='M60,0 C40,60 70,120 30,180 C-10,240 50,300 10,360 C-30,420 40,480 60,500 L0,500 L0,0 Z'/%3E%3Cpath fill='%23ffffff' d='M80,0 C60,80 90,160 40,240 C-10,320 80,400 30,480 C0,500 80,500 80,500 L0,500 L0,0 Z'/%3E%3C/svg%3E");
      background-size: 100% 100%;
      background-repeat: no-repeat;
    }
  }

  @media (max-width: 1024px) {
    .mobile-break {
      display: block;
    }
  }

  @media (max-width: 768px) {
    .app-container {
      flex-direction: column;
      max-width: none;
      width: 100vw;
      min-height: 100vh;
      height: auto;
      border-radius: 0;
      box-shadow: none;
    }

    .brand-panel {
      width: 100%;
      padding: 20px 15px 46px 15px;
      border-radius: 0;
      flex: 0 0 auto;
    }

    .logo-image {
      width: 120px;
      height: 120px;
    }

    .logo-container {
      margin: 10px 0;
    }

    .welcome-text {
      font-size: 0.95rem;
      margin-top: 4px;
    }

    .brand-desc {
      display: none;
    }

    .brand-footer {
      position: absolute;
      bottom: 12px;
      left: 50%;
      transform: translateX(-50%);
      width: 100%;
      justify-content: center;
    }

    .cloud-divider {
      top: auto;
      bottom: -60px;
      left: 0;
      right: 0;
      width: 100%;
      height: 65px;
      background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 500 100' preserveAspectRatio='none'%3E%3Cpath fill='%23ffffff' opacity='0.2' d='M0,50 C50,20 100,40 150,10 C200,-20 250,30 300,0 C350,-30 400,20 450,0 C500,-20 500,50 500,50 L500,0 L0,0 Z'/%3E%3Cpath fill='%23ffffff' opacity='0.5' d='M0,60 C60,40 120,70 180,30 C240,-10 300,50 360,10 C420,-30 480,40 500,60 L500,0 L0,0 Z'/%3E%3Cpath fill='%23ffffff' d='M0,80 C80,60 160,90 240,40 C320,-10 400,80 480,30 C500,0 500,80 500,80 L500,0 L0,0 Z'/%3E%3C/svg%3E");
      background-size: 100% 100%;
      background-repeat: no-repeat;
    }

    .form-panel {
      width: 100%;
      padding: 44px 20px 32px 20px;
      border-radius: 0;
      flex: 1;
      justify-content: flex-start;
    }

    .form-title {
      text-align: center;
      font-size: 1.2rem;
      margin-bottom: 18px;
    }

    .form-group {
      margin-bottom: 14px;
    }

    .form-label {
      margin-bottom: 4px;
      font-size: 0.78rem;
    }

    .form-input {
      padding: 10px 44px 10px 12px;
      font-size: 0.9rem;
    }

    .btn {
      padding: 11px 20px;
      font-size: 0.9rem;
    }

    .divider {
      margin: 1rem 0;
    }

    .button-group {
      justify-content: center;
    }
  }
</style>
