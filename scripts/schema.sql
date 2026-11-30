--
-- Database: `netops`
--

-- --------------------------------------------------------

--
-- Table structure for table `device`
--

CREATE TABLE `device` (
  `id` varchar(36) NOT NULL,
  `hostname` varchar(255) NOT NULL,
  `os` varchar(50) NOT NULL,
  `platform` varchar(255) NOT NULL,
  `arch` varchar(20) NOT NULL,
  `agent` varchar(44) NOT NULL,
  `ipaddress` varchar(44) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;

-- --------------------------------------------------------

--
-- Table structure for table `device_average`
--

CREATE TABLE `device_average` (
  `id` bigint(20) NOT NULL,
  `device_id` varchar(36) NOT NULL,
  `period_start` datetime NOT NULL,
  `mem_usage_percent` double NOT NULL,
  `cpu_usage_percent` double NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Table structure for table `device_disk_average`
--

CREATE TABLE `device_disk_average` (
  `id` bigint(20) NOT NULL,
  `device_average_id` bigint(20) NOT NULL,
  `mountpoint` varchar(255) NOT NULL,
  `usage_percent` double NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- --------------------------------------------------------

--
-- Table structure for table `disk`
--

CREATE TABLE `disk` (
  `id` bigint(20) NOT NULL,
  `report_id` bigint(20) NOT NULL,
  `mountpoint` varchar(255) NOT NULL,
  `usage_percent` double NOT NULL,
  `used_bytes` bigint(20) NOT NULL,
  `total_bytes` bigint(20) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;

-- --------------------------------------------------------

--
-- Table structure for table `report`
--

CREATE TABLE `report` (
  `id` bigint(20) NOT NULL,
  `send_at` datetime(6) NOT NULL,
  `device_id` varchar(36) NOT NULL,
  `uptime_seconds` bigint(20) NOT NULL,
  `mem_usage_percent` double NOT NULL,
  `mem_used_bytes` bigint(20) NOT NULL,
  `mem_total_bytes` bigint(20) NOT NULL,
  `cpu_usage_percent` double NOT NULL,
  `cpu_cores` int(11) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci;

--
-- Indexes for dumped tables
--

--
-- Indexes for table `device`
--
ALTER TABLE `device`
  ADD PRIMARY KEY (`id`);

--
-- Indexes for table `device_average`
--
ALTER TABLE `device_average`
  ADD PRIMARY KEY (`id`),
  ADD UNIQUE KEY `uq_device_period` (`device_id`,`period_start`);

--
-- Indexes for table `device_disk_average`
--
ALTER TABLE `device_disk_average`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_device_average_id` (`device_average_id`);

--
-- Indexes for table `disk`
--
ALTER TABLE `disk`
  ADD PRIMARY KEY (`id`),
  ADD KEY `report_id` (`report_id`);

--
-- Indexes for table `report`
--
ALTER TABLE `report`
  ADD PRIMARY KEY (`id`),
  ADD KEY `idx_device_send_at` (`device_id`,`send_at`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `device_average`
--
ALTER TABLE `device_average`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `device_disk_average`
--
ALTER TABLE `device_disk_average`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `disk`
--
ALTER TABLE `disk`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `report`
--
ALTER TABLE `report`
  MODIFY `id` bigint(20) NOT NULL AUTO_INCREMENT;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `device_disk_average`
--
ALTER TABLE `device_disk_average`
  ADD CONSTRAINT `fk_disk_device_average` FOREIGN KEY (`device_average_id`) REFERENCES `device_average` (`id`) ON DELETE CASCADE;

--
-- Constraints for table `disk`
--
ALTER TABLE `disk`
  ADD CONSTRAINT `disk_ibfk_1` FOREIGN KEY (`report_id`) REFERENCES `report` (`id`) ON DELETE CASCADE;

--
-- Constraints for table `report`
--
ALTER TABLE `report`
  ADD CONSTRAINT `report_ibfk_1` FOREIGN KEY (`device_id`) REFERENCES `device` (`id`) ON DELETE CASCADE;
COMMIT;
