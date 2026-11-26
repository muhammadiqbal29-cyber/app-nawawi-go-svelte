function createModalStore() {
  let isOpen = $state(false);
  let title = $state('');
  let message = $state('');
  let confirmText = $state('Ya, Lanjutkan');
  let cancelText = $state('Batal');
  let variant = $state('primary'); // 'primary' | 'warning' | 'danger'
  let hideCancel = $state(false);
  let resolvePromise = null;

  function settle(result) {
    isOpen = false;
    const resolve = resolvePromise;
    resolvePromise = null;
    if (resolve) resolve(result);
  }

  return {
    get isOpen() {
      return isOpen;
    },
    get title() {
      return title;
    },
    get message() {
      return message;
    },
    get confirmText() {
      return confirmText;
    },
    get cancelText() {
      return cancelText;
    },
    get variant() {
      return variant;
    },
    get hideCancel() {
      return hideCancel;
    },

    handleConfirm() {
      settle(true);
    },

    handleCancel() {
      settle(false);
    },

    show(opts = {}) {
      if (resolvePromise) {
        const prevResolve = resolvePromise;
        resolvePromise = null;
        prevResolve(false);
      }

      const normalized = typeof opts === 'string' ? { message: opts } : opts || {};
      title = normalized.title || 'Konfirmasi';
      message = normalized.message || '';
      confirmText = normalized.confirmText || 'Ya, Lanjutkan';
      cancelText = normalized.cancelText || 'Batal';
      variant = normalized.variant || 'primary';
      hideCancel = Boolean(normalized.hideCancel);
      isOpen = true;

      return new Promise((resolve) => {
        resolvePromise = resolve;
      });
    },

    alert(opts = {}) {
      const normalized = typeof opts === 'string' ? { message: opts } : opts || {};
      return this.show({
        title: normalized.title || 'Pemberitahuan',
        message: normalized.message || '',
        confirmText: normalized.confirmText || 'OK',
        variant: normalized.variant || 'warning',
        hideCancel: true
      });
    }
  };
}

export const modalStore = createModalStore();
