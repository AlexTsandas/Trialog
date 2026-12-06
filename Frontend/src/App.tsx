import { Navigate, Route, Routes } from 'react-router'
import AuthLayout from './components/AuthLayout'
import SignInPage from './pages/signIn'
import SignUpPage from './pages/signUp'

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/sign-in" replace />} />

      <Route element={<AuthLayout />}>
        <Route path="/sign-in" element={<SignInPage />} />
        <Route path="/sign-up" element={<SignUpPage />} />
      </Route>
    </Routes>
  )
}