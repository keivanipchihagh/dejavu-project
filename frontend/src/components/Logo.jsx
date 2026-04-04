import logoSvg from "../assets/logo.svg?raw";

export function Logo({ size = 22, className, ...rest }) {
  return (
    <span
      className={className}
      style={{
        width: size,
        height: size,
        display: "inline-flex",
        alignItems: "center",
        justifyContent: "center",
        flexShrink: 0,
      }}
      dangerouslySetInnerHTML={{ __html: logoSvg }}
      {...rest}
    />
  );
}
