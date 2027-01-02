-- Run on a disposable copy only. Everything is rolled back at the end.
\set ON_ERROR_STOP 1
BEGIN;
CREATE FUNCTION pg_temp.check(label text, ok boolean) RETURNS void LANGUAGE plpgsql AS $$ BEGIN IF ok IS NOT TRUE THEN RAISE EXCEPTION 'FAIL %',label; END IF; RAISE NOTICE 'PASS %',label; END $$;
CREATE FUNCTION pg_temp.refused(label text, q text) RETURNS void LANGUAGE plpgsql AS $$
BEGIN BEGIN EXECUTE q; EXCEPTION WHEN raise_exception OR check_violation OR foreign_key_violation OR unique_violation THEN RAISE NOTICE 'PASS %',label; RETURN; END; RAISE EXCEPTION 'FAIL % was accepted',label; END $$;
INSERT INTO orgs(id,name) VALUES(900,'T1'),(901,'T2');
INSERT INTO stations(id,name,org_id,code) VALUES(900,'T1',900,'T90000'),(901,'T2',901,'T90100');
INSERT INTO units(id,station_id,kind) VALUES(900,900,'fuel'),(901,901,'fuel');
INSERT INTO parties(id,unit_id,type,name,role) VALUES(900,900,'staff','Ahmed','salesman'),(901,900,'staff','Ali','salesman'),(902,901,'staff','Other','salesman'),(903,900,'supplier','Supp','');
INSERT INTO items(id,unit_id,name,price) VALUES(900,900,'Petrol',30000);
INSERT INTO shifts(id,unit_id,staff_id,entered_by,input) VALUES('night-0001',900,900,'Ahmed','{}'),('morn-00001',900,901,'Ali','{}'),('other-0001',901,902,'Other','{}');
INSERT INTO purchases(id,unit_id,supplier_id,item_id,invoice,qty,rate,old_rate,sale_rate,total,carriage,tip) VALUES('bill-00001',900,903,900,'B1',1,1,0,1,9500000,0,0);

-- A: handover, and B: short handover
INSERT INTO cash_moves(id,unit_id,client_id,type,amount,from_staff,to_staff,from_shift,created_by) VALUES(900,900,'TR-00001','handover',8000000,900,901,'night-0001','Ahmed'),(901,900,'TR-00002','handover',8000000,900,901,'night-0001','Ahmed');
SELECT pg_temp.refused('D duplicate request',$q$INSERT INTO cash_moves(unit_id,client_id,type,amount,from_staff,to_staff,from_shift,created_by) VALUES(900,'TR-00001','handover',1,900,901,'night-0001','x')$q$);
SELECT pg_temp.refused('F other business as receiver',$q$INSERT INTO cash_moves(unit_id,client_id,type,amount,from_staff,to_staff,from_shift,created_by) VALUES(900,'TR-00009','handover',1,900,902,'night-0001','x')$q$);
SELECT pg_temp.refused('F other business shift',$q$INSERT INTO cash_moves(unit_id,client_id,type,amount,from_staff,to_staff,from_shift,created_by) VALUES(900,'TR-00009','handover',1,900,901,'other-0001','x')$q$);
UPDATE cash_moves SET status='confirmed',received_amount=8000000,confirmed_by='Ali' WHERE id=900;
UPDATE cash_moves SET status='disputed',received_amount=7500000,confirmed_by='Ali' WHERE id=901;
SELECT pg_temp.check('B outstanding is 5,000',(SELECT move_outstanding(m)=500000 FROM cash_moves m WHERE id=901));
SELECT pg_temp.refused('B cannot be silently confirmed',$q$UPDATE cash_moves SET status='confirmed' WHERE id=901$q$);
SELECT pg_temp.refused('B received amount cannot be rewritten',$q$UPDATE cash_moves SET received_amount=8000000 WHERE id=901$q$);
SELECT pg_temp.refused('posted amount cannot be rewritten',$q$UPDATE cash_moves SET amount=1 WHERE id=900$q$);
SELECT pg_temp.refused('no delete',$q$DELETE FROM cash_moves WHERE id=900$q$);
SELECT pg_temp.refused('resolution above difference',$q$INSERT INTO handover_resolutions(unit_id,move_id,client_id,outcome,amount,responsible_staff,reason,actor) VALUES(900,901,'RS-00001','received_later',600000,901,'found','Owner')$q$);
INSERT INTO handover_resolutions(unit_id,move_id,client_id,outcome,amount,responsible_staff,reason,actor) VALUES(900,901,'RS-00002','received_later',500000,901,'found in drawer','Owner');
SELECT pg_temp.check('B closes only when explained',(SELECT status='confirmed' AND amount=received_amount+500000 FROM cash_moves WHERE id=901));

-- C, K, G: advances
INSERT INTO cash_moves(id,unit_id,client_id,type,amount,from_staff,to_staff,from_shift,purpose,created_by) VALUES(902,900,'AD-00001','purchase_advance',10000000,901,901,'morn-00001','stock purchase','Ali');
SELECT pg_temp.refused('unapproved advance cannot be settled',$q$INSERT INTO advance_settlements(unit_id,move_id,client_id,kind,amount,actor) VALUES(900,902,'ST-00000','cash_return',1,'Owner')$q$);
SELECT pg_temp.refused('approval needs an approver',$q$UPDATE cash_moves SET status='confirmed' WHERE id=902$q$);
UPDATE cash_moves SET status='confirmed',approved_by='Owner',approved_at=now() WHERE id=902;
INSERT INTO advance_settlements(unit_id,move_id,client_id,kind,purchase_id,amount,actor) VALUES(900,902,'ST-00001','purchase','bill-00001',9500000,'Owner');
SELECT pg_temp.refused('K over-settlement',$q$INSERT INTO advance_settlements(unit_id,move_id,client_id,kind,amount,actor) VALUES(900,902,'ST-00002','cash_return',500001,'Owner')$q$);
INSERT INTO advance_settlements(id,unit_id,move_id,client_id,kind,amount,actor) VALUES(903,900,902,'ST-00003','cash_return',500000,'Owner');
SELECT pg_temp.check('C advance settled exactly',(SELECT status='settled' AND move_outstanding(m)=0 FROM cash_moves m WHERE id=902));
SELECT pg_temp.refused('reversing a settled advance first needs its settlements reversed',$q$UPDATE cash_moves SET status='reversed',reversed_by='Owner',reversal_reason='wrong' WHERE id=902$q$);
UPDATE advance_settlements SET reversed_at=now(),reversed_by='Owner',reversal_reason='wrong entry' WHERE id=903;
SELECT pg_temp.check('L settlement reversal reopens and keeps history',(SELECT status='confirmed' AND move_outstanding(m)=500000 FROM cash_moves m WHERE id=902) AND (SELECT count(*)=2 FROM advance_settlements WHERE move_id=902));
SELECT pg_temp.refused('owner drawing needs a recipient',$q$INSERT INTO cash_moves(unit_id,client_id,type,amount,from_staff,from_shift,created_by) VALUES(900,'OD-00001','owner_drawing',1,901,'morn-00001','x')$q$);
INSERT INTO cash_moves(id,unit_id,client_id,type,amount,from_staff,from_shift,recipient_name,purpose,created_by) VALUES(904,900,'OD-00002','owner_drawing',100000,901,'morn-00001','Owner','personal use','Ali');
SELECT pg_temp.refused('G drawing cannot be settled as a purchase',$q$INSERT INTO advance_settlements(unit_id,move_id,client_id,kind,purchase_id,amount,actor) VALUES(900,904,'ST-00004','purchase','bill-00001',1,'Owner')$q$);

-- money locations
SELECT pg_temp.refused('manual transfer into advance is blocked',$q$INSERT INTO money(unit_id,account,amount,note) VALUES(900,'advance',1,'x')$q$);
SELECT pg_temp.refused('money cannot point at another business movement',$q$INSERT INTO money(unit_id,account,amount,note,move_id) VALUES(901,'transit',1,'x',900)$q$);
INSERT INTO money(unit_id,account,amount,note,move_id) VALUES(900,'transit',8000000,'handover out',900),(900,'transit',-8000000,'handover in',900);
SELECT pg_temp.check('A transit nets to zero',(SELECT sum(amount)=0 FROM money WHERE move_id=900));

-- E: reject and resubmit keeps the Transfer ID
INSERT INTO pending(id,unit_id,staff_id,input) VALUES('sub-000001',900,900,'{}'),('sub-000002',900,900,'{}');
INSERT INTO cash_moves(id,unit_id,client_id,type,amount,from_staff,to_staff,from_shift,created_by) VALUES(905,900,'TR-00005','handover',100,900,901,'sub-000001','Ahmed');
SELECT pg_temp.refused('link cannot move while the shift is live',$q$UPDATE cash_moves SET from_shift='sub-000002' WHERE id=905$q$);
UPDATE pending SET status='rejected' WHERE id='sub-000001';
UPDATE cash_moves SET from_shift='sub-000002' WHERE id=905;
SELECT pg_temp.check('E same Transfer ID after resubmit',(SELECT client_id='TR-00005' AND from_shift='sub-000002' FROM cash_moves WHERE id=905));
SELECT pg_temp.check('audit written',(SELECT count(*)>=8 FROM audit WHERE unit_id=900 AND detail LIKE 'Cash movement%'));
ROLLBACK;
