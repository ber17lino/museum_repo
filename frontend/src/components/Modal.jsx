export default function Modal({ children, onClose }) {
  return (
    <div className="modal" onClick={(event) => event.target === event.currentTarget && onClose()}>
      <div className="modal-content">
        <button className="modal-close" onClick={onClose}>
          {"\u00d7"}
        </button>
        {children}
      </div>
    </div>
  );
}
