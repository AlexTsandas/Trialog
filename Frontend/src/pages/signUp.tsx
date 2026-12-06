import axios from 'axios'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import SocialSignIn from '@/components/SocialSignIn'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

type SignupError = {
  error?: string
  attempts_remaining?: number
  restart_signup?: boolean
}

export default function SignUpPage() {
  const [step, setStep] = useState<'details' | 'verify' | 'complete'>('details')
  const [email, setEmail] = useState('')
  const [error, setError] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const isVerifying = step === 'verify'

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    const form = new FormData(event.currentTarget)
    setIsSubmitting(true)
    setError('')

    try {
      if (isVerifying) {
        await axios.post('/auth/verify-email', {
          email,
          code: form.get('code'),
        })
        setStep('complete')
        return
      }

      const signupEmail = String(form.get('email') ?? '').trim()

      await axios.post('/auth/signup', {
        username: String(form.get('username') ?? '').trim(),
        email: signupEmail,
        password: form.get('password'),
      })

      setEmail(signupEmail)
      setStep('verify')
    } catch (error) {
      const problem = axios.isAxiosError<SignupError>(error)
        ? error.response?.data
        : undefined

      if (problem?.restart_signup) {
        setStep('details')
      }

      const message = problem?.error ?? 'Could not complete signup. Please try again.'
      const attempts = problem?.attempts_remaining

      setError(
        typeof attempts === 'number'
          ? `${message}. Attempts remaining: ${attempts}.`
          : message,
      )
    } finally {
      setIsSubmitting(false)
    }
  }

  if (step === 'complete') {
    return (
      <>
        <h1 className="mb-3 text-2xl font-semibold">Account created</h1>
        <p role="status">Your email is verified and you’re signed in.</p>
      </>
    )
  }

  return (
    <>
      <h1 className="mb-5 text-2xl font-semibold">
        {isVerifying ? 'Verify your email' : 'Create an account'}
      </h1>
      {!isVerifying && <SocialSignIn />}

      <form key={step} onSubmit={handleSubmit} className="grid gap-4">
        {isVerifying ? (
          <div className="grid gap-2">
            <Label htmlFor="signup-code">Verification code</Label>
            <Input
              id="signup-code"
              name="code"
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              pattern="[0-9]{6}"
              maxLength={6}
              required
            />
            <p className="text-sm">Enter the six-digit code for {email}.</p>
          </div>
        ) : (
          <>
            <div className="grid gap-2">
              <Label htmlFor="signup-username">Username</Label>
              <Input id="signup-username" name="username" autoComplete="username" required />
            </div>

            <div className="grid gap-2">
              <Label htmlFor="signup-email">Email</Label>
              <Input
                id="signup-email"
                name="email"
                type="email"
                autoComplete="email"
                defaultValue={email}
                required
              />
            </div>

            <div className="grid gap-2">
              <Label htmlFor="signup-password">Password</Label>
              <Input
                id="signup-password"
                name="password"
                type="password"
                autoComplete="new-password"
                required
              />
            </div>
          </>
        )}

        {error && <p role="alert" className="text-sm text-red-300">{error}</p>}

        <Button type="submit" className="w-full" disabled={isSubmitting}>
          {isSubmitting
            ? 'Please wait…'
            : isVerifying
              ? 'Verify email'
              : 'Create account with email'}
        </Button>
      </form>

      <p className="mt-4 text-sm">
        Already have an account? <Link to="/sign-in" className="underline">Sign in</Link>
      </p>
    </>
  )
}
