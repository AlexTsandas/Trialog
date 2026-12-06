import axios from 'axios'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import SocialSignIn from '@/components/SocialSignIn'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export default function SignInPage() {
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [signedIn, setSignedIn] = useState(false)

  async function handleSignIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const form = new FormData(event.currentTarget)
    setIsSubmitting(true)
    setError('')
    setSignedIn(false)

    try {
      const { data } = await axios.post<{ access_token: string }>('/auth/login', {
        email: form.get('email'),
        password: form.get('password'),
      })

      await axios.get('/test', {
        headers: { Authorization: `Bearer ${data.access_token}` },
      })

      setSignedIn(true)
    } catch (error) {
      const message = axios.isAxiosError<{ error?: string }>(error)
        ? error.response?.data?.error
        : undefined

      setError(message ?? 'Could not complete sign-in. Check that Go is running.')
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <>
      <h1 className="mb-5 text-2xl font-semibold">Sign in to Trialog</h1>
      <SocialSignIn />

      <form className="grid gap-4" onSubmit={handleSignIn}>
        <div className="grid gap-2">
          <Label htmlFor="email">Email</Label>
          <Input id="email" name="email" type="email" autoComplete="email" required />
        </div>

        <div className="grid gap-2">
          <Label htmlFor="password">Password</Label>
          <Input
            id="password"
            name="password"
            type="password"
            autoComplete="current-password"
            required
          />
        </div>

        {error && <p role="alert" className="text-sm text-red-300">{error}</p>}

        <Button
          type="submit"
          disabled={isSubmitting}
          className="w-full bg-[#f36b32] text-[#0d0d0d] hover:bg-[#ff824c]"
        >
          {isSubmitting ? 'Signing in…' : 'Sign in with email'}
        </Button>

        {signedIn && <p role="status">Signed in. The protected request worked.</p>}
      </form>

      <p className="mt-4 text-sm">
        New to Trialog? <Link to="/sign-up" className="underline">Create an account</Link>
      </p>
    </>
  )
}
