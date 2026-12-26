/**
 * The letterhead every printed document uses, from Data induk > Profil.
 * Synthetic defaults stand in when a school profile has not been loaded yet.
 */
export type SchoolProfile = {
  foundation?: string;
  name: string;
  short: string;
  accreditation: string;
  ids: { label: string; value: string }[];
  address: string;
  phone: string;
  email: string;
  web: string;
  city: string;
  accent: string;
  principal: { name: string; id: string };
  treasurer: { name: string; id: string };
  committee: { name: string };
};

export const DEFAULT_SCHOOL_PROFILE: SchoolProfile = {
  foundation: "Yayasan Pendidikan Bina Bangsa",
  name: "SD Bina Bangsa",
  short: "SD Bina Bangsa",
  accreditation: "Terakreditasi A",
  ids: [
    { label: "NSM", value: "111232730000" },
    { label: "NPSN", value: "69900000" },
  ],
  address:
    "Jl. Cendana No. 12, Kel. Sukaluyu, Kec. Cibeunying Kaler, Kota Bandung, Jawa Barat 40123",
  phone: "(022) 7000 0000",
  email: "tu@binabangsa.cendekia.app",
  web: "binabangsa.cendekia.app",
  city: "Bandung",
  accent: "#1d4ed8",
  principal: { name: "Maryam Fauziah, S.Pd.I., M.Pd.", id: "NIP 198001010000010001" },
  treasurer: { name: "Sri Rahayu, S.E.", id: "NUPTK 0000000000000002" },
  committee: { name: "H. Dadang Suherman" },
};
