//! Explicit local IPC framing. A corrupt stream is closed, never resynchronized.
use std::io::{self, Read, Write};

pub fn read_frame(reader: &mut impl Read, maximum: usize) -> io::Result<Option<Vec<u8>>> {
    let mut header = [0; 4];
    loop {
        match reader.read(&mut header[..1]) {
            Ok(0) => return Ok(None),
            Ok(_) => break,
            Err(error) if error.kind() == io::ErrorKind::Interrupted => continue,
            Err(error) => return Err(error),
        }
    }
    reader.read_exact(&mut header[1..])?;
    let length = u32::from_be_bytes(header) as usize;
    if length == 0 || length > maximum {
        return Err(io::Error::new(
            io::ErrorKind::InvalidData,
            "worker frame byte budget",
        ));
    }
    let mut bytes = vec![0; length];
    reader.read_exact(&mut bytes)?;
    Ok(Some(bytes))
}

pub fn write_frame(writer: &mut impl Write, bytes: &[u8], maximum: usize) -> io::Result<()> {
    let length = u32::try_from(bytes.len())
        .map_err(|_| io::Error::new(io::ErrorKind::InvalidInput, "worker frame length"))?;
    if length == 0 || bytes.len() > maximum {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "worker frame byte budget",
        ));
    }
    writer.write_all(&length.to_be_bytes())?;
    writer.write_all(bytes)?;
    writer.flush()
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn exact_bound_and_multiple_frames_keep_boundaries() {
        let mut wire = Vec::new();
        write_frame(&mut wire, b"abcd", 4).unwrap();
        write_frame(&mut wire, b"ef", 4).unwrap();
        let mut input = wire.as_slice();
        assert_eq!(read_frame(&mut input, 4).unwrap(), Some(b"abcd".to_vec()));
        assert_eq!(read_frame(&mut input, 4).unwrap(), Some(b"ef".to_vec()));
        assert_eq!(read_frame(&mut input, 4).unwrap(), None);
    }
    #[test]
    fn reject_zero_and_oversize_before_allocating_payload() {
        for header in [0u32, 5, u32::MAX] {
            assert_eq!(
                read_frame(&mut header.to_be_bytes().as_slice(), 4)
                    .unwrap_err()
                    .kind(),
                io::ErrorKind::InvalidData
            );
        }
    }
    #[test]
    fn incomplete_headers_and_bodies_are_not_clean_eof() {
        for wire in [
            vec![0],
            vec![0, 0, 0],
            vec![0, 0, 0, 4],
            vec![0, 0, 0, 4, 1, 2, 3],
        ] {
            assert_eq!(
                read_frame(&mut wire.as_slice(), 4).unwrap_err().kind(),
                io::ErrorKind::UnexpectedEof
            );
        }
    }
    #[test]
    fn invalid_write_does_not_emit_a_prefix() {
        for bytes in [b"".as_slice(), b"abcde".as_slice()] {
            let mut wire = Vec::new();
            assert!(write_frame(&mut wire, bytes, 4).is_err());
            assert!(wire.is_empty());
        }
    }
}
