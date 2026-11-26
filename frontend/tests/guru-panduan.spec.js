import { test, expect } from '@playwright/test';

async function setupGuruShellMocks(page) {
  await page.addInitScript(() => {
    localStorage.setItem('siakad_role', 'guru');
    localStorage.setItem('siakad_active_sekolah_id', '1');
    localStorage.setItem('siakad_active_sekolah_name', 'SMP Islam Imam Nawawi');
    localStorage.setItem('siakad_active_ta_id', '2');
    localStorage.setItem('siakad_active_sem_id', '3');
    localStorage.setItem('siakad_active_ta_name', '2026/2027 - Ganjil');
  });

  await page.route('http://localhost:8080/api/**', async (route) => {
    const url = route.request().url();
    const json = (data) =>
      route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) });

    if (url.includes('/api/system/status')) return json({ maintenance_mode: false });
    if (url.includes('/api/me')) return json({ id: 1, role: 'guru', nama: 'Ust. Ahmad', email: 'guru@siakad.com' });
    if (url.includes('/api/guru/me/profil')) {
      return json({
        nama_lengkap: 'Ust. Ahmad',
        akses_sekolah: JSON.stringify({
          '1': ['input_tahsin', 'input_tahfiz', 'input_diniyah', 'rapor_keseharian', 'konfigurasi_materi', 'cetak_rapor', 'log_aktivitas']
        })
      });
    }
    if (url.includes('/api/guru/sekolah')) {
      return json({
        data: [
          {
            id: 1,
            nama_sekolah: 'SMP Islam Imam Nawawi',
            jenjang: 'SMP',
            fitur: JSON.stringify(['input_tahsin', 'input_tahfiz', 'input_diniyah', 'rapor_keseharian', 'konfigurasi_materi', 'cetak_rapor'])
          }
        ]
      });
    }
    if (url.includes('/api/guru/tahun-ajaran')) {
      return json([
        {
          id: 2,
          nama_tahun: '2026/2027',
          status: 'Active',
          semesters: [{ id: 3, tipe_semester: 'Ganjil', status_aktif: true }]
        }
      ]);
    }
    return json([]);
  });
}

test.describe('Panduan Guru & HelpModal', () => {
  test('/guru/panduan menampilkan alur berurutan, quick-nav, FAQ interaktif, dan tanpa overflow', async ({ page }) => {
    await setupGuruShellMocks(page);
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto('/guru/panduan', { waitUntil: 'networkidle' });

    await expect(
      page.getByRole('heading', { name: 'Mulai Menggunakan Aplikasi untuk Pertama Kali' })
    ).toBeVisible();

    await page.screenshot({
      path: '/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/panduan_top.png',
      fullPage: false
    });

    const sectionIds = [
      'langkah-awal',
      'absensi-guru',
      'konfigurasi',
      'input-nilai',
      'rapor',
      'fitur-lain',
      'offline-sync',
      'faq'
    ];
    for (const id of sectionIds) {
      await expect(page.locator(`#${id}`)).toBeVisible();
    }

    // Ensure no raw markdown asterisks rendered in visible guide prose
    const containerText = await page.locator('.panduan-container').innerText();
    expect(containerText).not.toContain('*(');
    expect(containerText).not.toContain(')*');

    // Check inline <strong> inside indicator paragraph stays inline (not block-broken)
    const inlineStrongDisplay = await page
      .locator('#offline-sync .indicator-item p strong')
      .first()
      .evaluate((el) => getComputedStyle(el).display);
    expect(inlineStrongDisplay).toBe('inline');

    // FAQ accordion toggle
    const faqTriggers = page.locator('.faq-trigger');
    await expect(faqTriggers).toHaveCount(4);
    await faqTriggers.nth(1).click();
    await expect(faqTriggers.nth(1)).toHaveAttribute('aria-expanded', 'true');
    await expect(page.locator('.faq-answer')).toContainText('Tahun Ajaran');

    // No desktop overflow
    const desktopOverflow = await page.evaluate(
      () => document.documentElement.scrollWidth > document.documentElement.clientWidth
    );
    expect(desktopOverflow).toBe(false);

    await page.locator('#offline-sync').scrollIntoViewIfNeeded();
    await page.screenshot({
      path: '/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/panduan_desktop.png',
      fullPage: false
    });

    // HelpModal check from header button
    await page.getByRole('button', { name: 'Bantuan Kontekstual' }).click();
    await expect(page.locator('#help-modal-title')).toHaveText('Panduan Umum Aplikasi');
    await expect(page.locator('.modal-body')).toContainText('Cek Jenjang & Tahun Ajaran');
    await page.getByRole('button', { name: 'Tutup bantuan' }).click();
  });

  test('/guru/panduan tampil rapi di layar mobile 390px tanpa horizontal overflow', async ({ page }) => {
    await setupGuruShellMocks(page);
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto('/guru/panduan', { waitUntil: 'networkidle' });

    await expect(
      page.getByRole('heading', { name: 'Mulai Menggunakan Aplikasi untuk Pertama Kali' })
    ).toBeVisible();

    const mobileOverflow = await page.evaluate(
      () => document.documentElement.scrollWidth > document.documentElement.clientWidth + 1
    );
    expect(mobileOverflow).toBe(false);

    await page.screenshot({
      path: '/home/muhammad-iqbal/.gemini/antigravity/brain/f1de3f3f-08fb-4c34-80c9-6135ae34d804/scratch/panduan_mobile.png',
      fullPage: false
    });
  });
});
