import { SchoolIcon, HelpCircleIcon } from './LoginIcons'

function LoginHeader({
  brandName = 'Edukasi Terbuka',
  helpLabel = 'Bantuan',
  onBrandClick,
  onHelpClick,
}) {
  return (
    <header className="login-header">
      <div className="login-header-inner">
        <a
          className="login-brand"
          href="#top"
          onClick={(event) => {
            event.preventDefault()
            onBrandClick?.()
          }}
        >
          <span className="login-brand-icon">
            <SchoolIcon size={20} />
          </span>
          <span className="login-brand-name">{brandName}</span>
        </a>

        <a
          className="login-help-btn"
          href="#bantuan"
          onClick={(event) => {
            event.preventDefault()
            onHelpClick?.()
          }}
        >
          <HelpCircleIcon size={18} />
          <span>{helpLabel}</span>
        </a>
      </div>
    </header>
  )
}

export default LoginHeader
