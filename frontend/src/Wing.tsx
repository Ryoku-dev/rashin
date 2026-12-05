import { useEffect, useRef } from 'react';

export function Wing() {
  const wing = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const element = wing.current!;
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    let pending = 0;
    let x = 0;
    let y = 0;
    function reset() {
      cancelAnimationFrame(pending);
      pending = 0;
      delete element.dataset.pulled;
      element.style.removeProperty('--pull-x');
      element.style.removeProperty('--pull-y');
    }
    function move(event: PointerEvent) {
      if (event.pointerType === 'touch' || motion.matches) return;
      x = event.clientX;
      y = event.clientY;
      if (pending) return;
      pending = requestAnimationFrame(() => {
        pending = 0;
        const { left, top, width, height } = element.getBoundingClientRect();
        const offset = (distance: number, span: number) =>
          Math.max(-1, Math.min(1, 2 * distance / span)) * width * 0.006;
        element.dataset.pulled = '';
        element.style.setProperty('--pull-x', `${offset(x - left - width / 2, innerWidth)}px`);
        element.style.setProperty('--pull-y', `${offset(y - top - height / 2, innerHeight)}px`);
      });
    }
    window.addEventListener('pointermove', move, { passive: true });
    window.addEventListener('blur', reset);
    document.documentElement.addEventListener('pointerleave', reset);
    motion.addEventListener('change', reset);
    return () => {
      window.removeEventListener('pointermove', move);
      window.removeEventListener('blur', reset);
      document.documentElement.removeEventListener('pointerleave', reset);
      motion.removeEventListener('change', reset);
      reset();
    };
  }, []);
  return <div className="wing" ref={wing} aria-hidden="true"><i /><i /><i /></div>;
}
