import { useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import AuthLayout from '../components/AuthLayout'
import Field from '../components/Field'
import { asString, callApi } from '../lib/api'
import { saveTokens } from '../lib/auth'
import { messageFor } from '../lib/messages'

export default function Login() {
  const navigate = useNavigate()
  const location = useLocation()

  const registered = (location.state as { registered?: boolean } | null)?.registered === true

  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [formError, setFormError] = useState<string | null>(null)
  const [errorCode, setErrorCode] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    setSubmitting(true)
    setFormError(null)
    setErrorCode(null)

    const response = await callApi('/api/v1/auth/login', {
      method: 'POST',
      body: { username, password },
    })

    setSubmitting(false)

    if (response.status === 200 && response.data !== null) {
      const accessToken = asString(response.data.token)
      const refreshToken = asString(response.data.refresh_token)

      if (accessToken !== '' && refreshToken !== '') {
        saveTokens(accessToken, refreshToken)
        navigate('/dashboard', { replace: true })

        return
      }
    }

    setErrorCode(response.errorCode)
    setFormError(messageFor(response.errorCode))
  }

  return (
    <AuthLayout
      title="Welcome back."
      lead="Sign in to continue to your profile."
      onSubmit={handleSubmit}
      footnote={
        <>
          New here?{' '}
          <Link to="/register" className="font-semibold text-primary">
            Create an account
          </Link>
        </>
      }
    >
      {registered ? <p className="text-sm font-semibold text-primary">Account created. Sign in.</p> : null}

      <Field
        id="username"
        label="Username"
        value={username}
        autoComplete="username"
        onChange={setUsername}
      />
      <Field
        id="password"
        label="Password"
        type="password"
        value={password}
        autoComplete="current-password"
        onChange={setPassword}
      />

      {formError !== null ? (
        <div className="space-y-2">
          <p role="alert" className="text-sm text-destructive">
            {formError}
          </p>
          {errorCode === 'invalid_credentials' ? (
            <p className="text-sm opacity-70">
              Don&apos;t have an account yet?{' '}
              <Link to="/register" className="font-semibold text-primary">
                Create one first
              </Link>
            </p>
          ) : null}
        </div>
      ) : null}

      <button
        type="submit"
        disabled={submitting}
        className="w-full cursor-pointer bg-primary py-3 text-base font-semibold text-on-primary transition-opacity duration-200 hover:opacity-90 disabled:cursor-default disabled:opacity-60"
      >
        {submitting ? 'Signing in…' : 'Sign in'}
      </button>
    </AuthLayout>
  )
}
