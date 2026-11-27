import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthLayout from '../components/AuthLayout'
import Field from '../components/Field'
import { callApi } from '../lib/api'
import { messageFor } from '../lib/messages'

type FieldName = 'name' | 'username' | 'password'

function fieldFor(errorCode: string | null): FieldName | null {
  if (errorCode === 'invalid_name') return 'name'

  if (errorCode === 'invalid_username' || errorCode === 'username_already_taken') return 'username'

  if (errorCode === 'invalid_password') return 'password'

  return null
}

export default function Register() {
  const navigate = useNavigate()

  const [name, setName] = useState('')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [errors, setErrors] = useState<Partial<Record<FieldName, string>>>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    setSubmitting(true)
    setErrors({})
    setFormError(null)

    const response = await callApi('/api/v1/auth/register', {
      method: 'POST',
      body: { name, username, password },
    })

    setSubmitting(false)

    if (response.status === 201) {
      navigate('/login', { state: { registered: true } })

      return
    }

    const field = fieldFor(response.errorCode)

    if (field !== null) {
      setErrors({ [field]: messageFor(response.errorCode) })

      return
    }

    setFormError(messageFor(response.errorCode))
  }

  return (
    <AuthLayout
      title="Join Lattice."
      lead="Create your account. Your name, a username and a password are all it takes."
      onSubmit={handleSubmit}
      footnote={
        <>
          Already have an account?{' '}
          <Link to="/login" className="font-semibold text-primary">
            Sign in
          </Link>
        </>
      }
    >
      <Field
        id="name"
        label="Name"
        value={name}
        autoComplete="name"
        onChange={setName}
        error={errors.name}
      />
      <Field
        id="username"
        label="Username"
        value={username}
        autoComplete="username"
        onChange={setUsername}
        error={errors.username}
      />
      <Field
        id="password"
        label="Password"
        type="password"
        value={password}
        autoComplete="new-password"
        onChange={setPassword}
        error={errors.password}
      />

      {formError !== null ? (
        <p role="alert" className="text-sm text-destructive">
          {formError}
        </p>
      ) : null}

      <button
        type="submit"
        disabled={submitting}
        className="w-full cursor-pointer bg-primary py-3 text-base font-semibold text-on-primary transition-opacity duration-200 hover:opacity-90 disabled:cursor-default disabled:opacity-60"
      >
        {submitting ? 'Creating account…' : 'Create account'}
      </button>
    </AuthLayout>
  )
}
