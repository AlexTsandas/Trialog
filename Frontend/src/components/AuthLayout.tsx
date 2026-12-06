import { Outlet } from 'react-router'
import './AuthLayout.css'

export default function AuthLayout() {
  return (
    <main className="auth-page dark bg-[#0d0d0d] text-[#f5f2eb]">
      <div className="vinyl-position" aria-hidden="true">
        <div className="vinyl-record" />
      </div>

      <section className="auth-card" aria-label="Trialog account">
        <div className="mb-4 text-sm font-semibold">
          Trialog<span className="text-[#f36b32]">.</span>
        </div>

        <Outlet />
      </section>
    </main>
  )
}
