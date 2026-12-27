const DEFAULT_FOOTER_LINKS = [
  { id: 'bantuan', label: 'Bantuan', href: '#bantuan' },
  { id: 'privasi', label: 'Kebijakan Privasi', href: '#privasi' },
  { id: 'syarat', label: 'Syarat & Ketentuan', href: '#syarat' },
]

function LoginFooter({
  copyrightText = '© 2025 Edukasi Terbuka. Hak Cipta Dilindungi.',
  links = DEFAULT_FOOTER_LINKS,
  onLinkClick,
}) {
  return (
    <footer className="login-footer">
      <div className="login-footer-inner">
        <p className="login-copyright">{copyrightText}</p>
        <nav className="login-footer-nav" aria-label="Tautan bantuan dan kebijakan">
          {links.map((link) => (
            <a
              key={link.id}
              href={link.href}
              className="login-footer-link"
              onClick={(event) => {
                event.preventDefault()
                onLinkClick?.(link)
              }}
            >
              {link.label}
            </a>
          ))}
        </nav>
      </div>
    </footer>
  )
}

export default LoginFooter
