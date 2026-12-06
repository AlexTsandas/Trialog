import { buttonVariants } from '@/components/ui/button'

export default function SocialSignIn() {
  const buttonClass = buttonVariants({
    variant: 'outline',
    className: 'h-10 w-full gap-2 px-2 text-xs max-[520px]:h-11 max-[520px]:text-sm',
  })

  return (
    <div className="mb-4 grid gap-3">
      <div className="grid grid-cols-2 gap-2">
        <a className={buttonClass} href="/auth/google/start" aria-label="Continue with Google">
          <img src="/google.png" alt="" className="size-[18px] shrink-0 object-contain" />
          <span><span className="max-[520px]:hidden">Continue with </span>Google</span>
        </a>

        <a className={buttonClass} href="/auth/github/start" aria-label="Continue with GitHub">
          <img src="/github.png" alt="" className="size-[18px] shrink-0 object-contain" />
          <span><span className="max-[520px]:hidden">Continue with </span>GitHub</span>
        </a>
      </div>

      <div className="flex items-center gap-3 text-xs text-[#b8b2aa]">
        <span className="h-px flex-1 bg-[#3b3b3b]" aria-hidden="true" />
        or use email
        <span className="h-px flex-1 bg-[#3b3b3b]" aria-hidden="true" />
      </div>
    </div>
  )
}
