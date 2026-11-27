import type { FormEvent, ReactNode } from 'react'

type AuthLayoutProps = {
  title: string
  lead: string
  children: ReactNode
  onSubmit: (event: FormEvent<HTMLFormElement>) => void
  footnote: ReactNode
}

export default function AuthLayout({ title, lead, children, onSubmit, footnote }: AuthLayoutProps) {
  return (
    <div className="flex min-h-screen items-center justify-center px-6 py-16">
      <div className="w-full max-w-sm">
        <p className="flex items-center gap-2.5 text-base font-extrabold tracking-tight">
          <img src="/lattice-logo.png" alt="Lattice logo" className="h-8 w-8" />
          Lattice
        </p>
        <h1 className="mt-10 text-4xl font-extrabold tracking-tight md:text-5xl">{title}</h1>
        <p className="mt-4 text-base leading-relaxed text-muted-foreground">{lead}</p>
        <form onSubmit={onSubmit} className="mt-12 space-y-8" noValidate>
          {children}
        </form>
        <div className="mt-12 text-sm text-muted-foreground">{footnote}</div>
      </div>
    </div>
  )
}
