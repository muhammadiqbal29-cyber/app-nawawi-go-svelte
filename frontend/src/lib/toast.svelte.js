function createToastStore() {
  let messages = $state([]);
  const timers = new Map();

  function dismiss(id) {
    const timer = timers.get(id);
    if (timer) {
      clearTimeout(timer);
      timers.delete(id);
    }
    messages = messages.filter((m) => m.id !== id);
  }

  return {
    get messages() {
      return messages;
    },
    dismiss,
    show(text, type = 'info', duration) {
      const id = Date.now() + Math.floor(Math.random() * 10000);
      const effectiveDuration =
        typeof duration === 'number' ? duration : type === 'error' ? 4500 : 3200;

      messages.push({ id, text, type });

      if (effectiveDuration > 0) {
        const timer = setTimeout(() => {
          dismiss(id);
        }, effectiveDuration);
        timers.set(id, timer);
      }
      return id;
    }
  };
}

export const toastStore = createToastStore();
