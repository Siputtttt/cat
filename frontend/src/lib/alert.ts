import Swal, { type SweetAlertIcon } from 'sweetalert2'

const baseModal = Swal.mixin({
  buttonsStyling: false,
  customClass: {
    popup: 'pg-swal-popup',
    title: 'pg-swal-title',
    htmlContainer: 'pg-swal-text',
    actions: 'pg-swal-actions',
    confirmButton: 'pg-swal-btn pg-swal-confirm',
    cancelButton: 'pg-swal-btn pg-swal-cancel',
  },
  confirmButtonText: 'Mengerti',
})

const baseToast = Swal.mixin({
  toast: true,
  position: 'top-end',
  showConfirmButton: false,
  timer: 2800,
  timerProgressBar: true,
  customClass: {
    popup: 'pg-swal-toast',
    title: 'pg-swal-toast-title',
    htmlContainer: 'pg-swal-toast-text',
  },
  didOpen(el) {
    el.addEventListener('mouseenter', Swal.stopTimer)
    el.addEventListener('mouseleave', Swal.resumeTimer)
  },
})

export function toastSuccess(title: string, text?: string) {
  return baseToast.fire({ icon: 'success', title, text })
}

export function toastInfo(title: string, text?: string) {
  return baseToast.fire({ icon: 'info', title, text })
}

export function toastWarning(title: string, text?: string) {
  return baseToast.fire({ icon: 'warning', title, text, timer: 3400 })
}

export function toastError(title: string, text?: string) {
  return baseToast.fire({ icon: 'error', title, text, timer: 3800 })
}

export function alertSuccess(title: string, text?: string) {
  return baseModal.fire({ icon: 'success', title, text })
}

export function alertError(title: string, text?: string) {
  return baseModal.fire({ icon: 'error', title, text })
}

export function alertWarning(title: string, text?: string) {
  return baseModal.fire({ icon: 'warning', title, text })
}

export function alertInfo(title: string, text?: string) {
  return baseModal.fire({ icon: 'info', title, text })
}

export interface ConfirmOptions {
  title: string
  text: string
  confirmText?: string
  cancelText?: string
  icon?: SweetAlertIcon
  dangerous?: boolean
}

export async function confirmAction(options: ConfirmOptions): Promise<boolean> {
  const result = await baseModal.fire({
    icon: options.icon ?? (options.dangerous ? 'warning' : 'question'),
    title: options.title,
    text: options.text,
    showCancelButton: true,
    reverseButtons: true,
    focusCancel: Boolean(options.dangerous),
    confirmButtonText: options.confirmText ?? 'Ya, Lanjutkan',
    cancelButtonText: options.cancelText ?? 'Batal',
    customClass: {
      popup: 'pg-swal-popup',
      title: 'pg-swal-title',
      htmlContainer: 'pg-swal-text',
      actions: 'pg-swal-actions',
      confirmButton: options.dangerous ? 'pg-swal-btn pg-swal-danger' : 'pg-swal-btn pg-swal-confirm',
      cancelButton: 'pg-swal-btn pg-swal-cancel',
    },
  })
  return result.isConfirmed
}
